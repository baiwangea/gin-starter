// 这是程序的入口，对应命令：go run ./cmd/server
//
// 建议阅读顺序：
//  1. 本文件：程序怎么启动、怎么关闭
//  2. internal/server：浏览器能访问哪些地址
//  3. internal/handler：一个接口从读 JSON 到写 JSON
//  4. internal/model：金额和日期怎么检查
//  5. internal/store：SQL 怎么读写 SQLite
//  6. internal/web：页面模板，以及页面里的脚本怎么调接口
//  7. internal/telegram：聊天机器人怎么把一句话记进同一本账
//
// 先认识几个后面反复出现的写法：
//   - err != nil：上一步失败了。Go 不用 try/catch，错误是普通返回值，必须当场处理。
//   - defer：函数结束时才执行，常用来关闭文件、取消超时。
//   - & 取地址，得到指针；* 表示这个变量存的是地址，不是值本身。
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"pocket-ledger/internal/config"
	"pocket-ledger/internal/server"
	"pocket-ledger/internal/store"
	"pocket-ledger/internal/telegram"

	"github.com/gin-gonic/gin"
)

// main 是 Go 程序的起点。package main 才能编译成可执行文件，库代码不能叫 main。
func main() {
	// run 把真正的启动过程包起来，这样失败时只在一个地方退出。
	if err := run(); err != nil {
		// Fatal 打印错误并结束进程。端口被占用、数据库打不开，都会走到这里。
		log.Fatal(err)
	}
}

func run() error {
	// 先读项目根目录的 .env，再读下面的环境变量。
	// 必须在判断 GIN_MODE 之前调用，否则 .env 里的 GIN_MODE 来不及生效。
	if err := config.LoadDotEnv(); err != nil {
		return err
	}

	// 先读配置，再按 GIN_MODE 决定要不要打印路由表。
	// 必须在创建路由之前设置，否则这张表已经按 debug 打出去了。
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	switch cfg.GinMode {
	case "release":
		gin.SetMode(gin.ReleaseMode)
	case "test":
		gin.SetMode(gin.TestMode)
	default:
		gin.SetMode(gin.DebugMode)
	}
	log.Printf("当前环境：%s", config.AppEnvLabel(cfg.AppEnv))
	for _, hint := range config.ProductionHints(cfg) {
		log.Printf("注意：%s", hint)
	}
	db, err := store.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	// defer 登记「函数返回前要做的事」。无论下面从哪一行 return，连接都会关掉。
	defer db.Close()

	if cfg.Seed {
		// Context 用来表示「这件事最多做 5 秒」。
		// 种子数据用自己的超时，不要和后面整个网站的生命周期绑在一起。
		// cancel 必须调用，否则超时计时器会一直占着。
		seedCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		seeded, err := db.SeedIfEmpty(seedCtx)
		cancel()
		if err != nil {
			return err
		}
		if seeded {
			log.Printf("数据库是空的，已写入几笔示例数据")
		}
	}

	// http.Server 是真正听端口的对象。
	// Handler 是 Gin 路由：每个请求先到这里，再按 URL 分给页面或接口。
	// 不用 gin 自带的 r.Run，是为了能在 Ctrl+C 时先把已经进来的请求处理完。
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           server.New(db, server.Options{AccessLog: cfg.AccessLog, TrustedProxies: cfg.TrustedProxies}),
		ReadHeaderTimeout: cfg.ReadHeaderTimeout, // 防止有人连上后一直不发送请求头
	}

	// ListenAndServe 会一直阻塞，所以放进新的 goroutine（可以理解为一条并行的执行线）。
	// 它把错误送进 errCh。容量是 1：即使这边还没人接收，发送也不会卡住。
	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.ListenAndServe()
	}()

	log.Printf("监听 %s", cfg.Addr)
	log.Printf("打开浏览器访问 %s", browseURL(cfg))
	log.Printf("数据库文件 %s", cfg.DBPath)

	// 机器人和网站同时跑。token 为空就跳过，不影响打开网页。
	// botCancel 在 Ctrl+C 时调用，Run 里的长轮询会跟着停。
	// botDone 用来等机器人真正退出，再关闭数据库，避免还在记账时把文件关掉。
	botCtx, botCancel := context.WithCancel(context.Background())
	defer botCancel()
	botDone := make(chan struct{})
	if cfg.TelegramToken == "" {
		close(botDone)
		log.Printf("TELEGRAM_BOT_TOKEN 为空，不启动 Telegram 机器人")
	} else {
		go func() {
			defer close(botDone)
			err := telegram.Run(botCtx, cfg.TelegramToken, cfg.TelegramChatID, cfg.TelegramPollTimeout, db)
			if err != nil && !errors.Is(err, context.Canceled) {
				log.Printf("Telegram 机器人退出：%v", err)
			}
		}()
	}

	// 操作系统发来 Ctrl+C（SIGINT）或终止信号（SIGTERM）时，往 quit 里送一个值。
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(quit)

	// select 同时等两件事，谁先发生就走谁。
	select {
	case err := <-errCh:
		// 常见情况是端口已经被占用。ErrServerClosed 是我们主动 Shutdown 之后才出现的，这里还没关。
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-quit:
		log.Printf("正在关闭，等待已收到的请求结束")
		botCancel()
		select {
		case <-botDone:
		case <-time.After(3 * time.Second):
			log.Printf("Telegram 机器人未在 3 秒内退出，继续关闭网站")
		}
		ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		// Shutdown 停止接新请求，并等手头的请求结束，最多等 HTTP_SHUTDOWN_TIMEOUT。
		if err := srv.Shutdown(ctx); err != nil {
			return err
		}
		return nil
	}
}

// browseURL 决定启动日志里打印哪个地址。
// PUBLIC_URL 适合前面有域名和 HTTPS 的时候。没写时，只监听端口就补上 127.0.0.1。
func browseURL(cfg config.Config) string {
	if cfg.PublicURL != "" {
		return cfg.PublicURL
	}
	addr := cfg.Addr
	if strings.HasPrefix(addr, ":") {
		addr = "127.0.0.1" + addr
	}
	return "http://" + addr
}
