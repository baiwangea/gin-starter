// 命令 pocket-ledger 启动口袋记账。
//
// 建议阅读顺序：
//  1. 本文件：程序怎么启动、怎么关闭
//  2. internal/server：有哪些 URL
//  3. internal/handler：请求怎么变成一次数据库操作
//  4. internal/model：金额和日期怎么校验
//  5. internal/store：SQL 怎么写
//  6. internal/web：页面路由用的模板，以及每个页面怎么调用接口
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

	"github.com/gin-gonic/gin"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// Gin 在 init 里会读 GIN_MODE。debug（默认）会在启动时打印路由表，学习时有用。
	// 正式跑可以：GIN_MODE=release go run ./cmd/server
	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	cfg := config.Load()
	db, err := store.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer db.Close()

	if cfg.Seed {
		// 单独一个超时，不要和后面整个进程的生命周期绑在一起。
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

	// 不用 r.Run。自己持有 http.Server，才能在 Ctrl+C 时把已经进来的请求处理完再退出。
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           server.New(db),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.ListenAndServe()
	}()

	log.Printf("打开浏览器访问 http://%s", listenURL(cfg.Addr))
	log.Printf("数据库文件 %s", cfg.DBPath)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(quit)

	select {
	case err := <-errCh:
		// 端口被占用等情况。http.ErrServerClosed 只有 Shutdown 之后才会出现，这里还没关。
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-quit:
		log.Printf("正在关闭，等待已收到的请求结束")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			return err
		}
		return nil
	}
}

func listenURL(addr string) string {
	if strings.HasPrefix(addr, ":") {
		return "127.0.0.1" + addr
	}
	return addr
}
