// Package server 把「哪个网址交给谁」登记好。
//
// Gin 的路由就是一张表：方法 + 路径 → 处理函数。
// r.GET("/health", handler.Health) 的意思是：收到 GET /health 时调用 Health。
// :id 是路径参数，/api/transactions/12 里的 12 可以用 c.Param("id") 拿到。
//
// 页面和接口是两套地址。页面是 Vue 单页应用，/api 返回 JSON。
// 想看全部地址，读 New 函数即可。
package server

import (
	"io/fs"
	"net/http"
	"strconv"
	"strings"

	"pocket-ledger/internal/handler"
	"pocket-ledger/internal/middleware"
	"pocket-ledger/internal/store"
	"pocket-ledger/internal/web"

	"github.com/gin-gonic/gin"
)

// Options 是和路由有关、但不是账本数据的开关。来自 .env，由 main 传进来。
type Options struct {
	// AccessLog 为 false 时不记录每一条访问。
	AccessLog bool
	// TrustedProxies 是可信反向代理。nil 表示请求直接来自浏览器。
	TrustedProxies []string
}

// New 组装路由。
//
// 中间件的注册顺序就是包裹顺序：先注册的包在最外面。
// 访问日志放在 Recovery 外面，这样 panic 被接住之后，日志仍能记下 500。
func New(db *store.SQLite, opts Options) *gin.Engine {
	r := gin.New()

	// 没写 TRUSTED_PROXIES 时传 nil：不信任 X-Forwarded-For，客户端没法伪造来源 IP。
	// 前面有 Nginx 时，把 Nginx 的地址传进来，日志里才是访客 IP 而不是 Nginx 自己。
	if err := r.SetTrustedProxies(opts.TrustedProxies); err != nil {
		panic(err)
	}

	// Use 注册中间件。每个请求都会先经过它们，再进入具体的处理函数。
	// 先注册的包在外面：日志包住 Recovery，所以就算处理函数 panic，日志也能记下 500。
	chain := []gin.HandlerFunc{middleware.RequestID()}
	if opts.AccessLog {
		chain = append(chain, middleware.AccessLog())
	}
	chain = append(chain, middleware.Recovery())
	r.Use(chain...)

	r.GET("/health", handler.Health)
	registerApp(r)

	// Group 给一组路由加共同前缀。下面写的是 /transactions，实际地址是 /api/transactions。
	// 页面用的 /transactions 没有 /api 前缀，两边不会抢同一个地址。
	h := handler.New(db)
	api := r.Group("/api")
	{
		api.GET("/categories", h.Categories)
		api.GET("/summary", h.Summary)
		api.GET("/dashboard", h.Dashboard)
		api.GET("/dashboard/export.csv", h.DashboardCSV)
		api.GET("/transactions", h.List)
		api.POST("/transactions", h.Create)
		api.GET("/transactions/:id", h.Get)
		api.PUT("/transactions/:id", h.Update)
		api.DELETE("/transactions/:id", h.Delete)
	}

	// 没登记过的地址分两类：
	// /api 开头的是写错的接口，返回 JSON 404；
	// 其余是写错的页面地址，把 Vue 应用发过去并带上 404 状态码，
	// Vue 路由会显示「没有这个页面」，而不是浏览器自己的报错页。
	r.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{"ok": false, "error": "接口不存在"})
			return
		}
		serveIndex(c, http.StatusNotFound)
	})
	return r
}

// registerApp 注册 Vue 单页应用。
//
// 源码在 web/（Vue 3 + Vite），构建产物在 internal/web/app，
// 已经用 go:embed 打进二进制。所有页面地址都返回同一份 index.html，
// 具体显示概览、明细还是月报，由 Vue 路由看地址栏决定。
// 这样刷新 /transactions 也不会 404，旧书签的地址保持不变。
func registerApp(r *gin.Engine) {
	// 打包好的 JS 和 CSS。文件名带哈希，内容变了文件名就变，
	// 所以可以放心让浏览器缓存；index.html 则每次都重新拿。
	assets := http.StripPrefix("/assets/", http.FileServer(http.FS(assetsFS())))
	r.GET("/assets/*filepath", func(c *gin.Context) {
		c.Header("Cache-Control", "public, max-age=31536000, immutable")
		assets.ServeHTTP(c.Writer, c.Request)
	})

	page := func(c *gin.Context) { serveIndex(c, http.StatusOK) }
	r.GET("/", page)
	r.GET("/transactions", page)
	r.GET("/transactions/new", page)
	r.GET("/transactions/:id/edit", func(c *gin.Context) {
		// id 不是正整数的地址不存在，例如 /transactions/abc/edit。
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || id <= 0 {
			serveIndex(c, http.StatusNotFound)
			return
		}
		serveIndex(c, http.StatusOK)
	})
	r.GET("/summary", page)
	r.GET("/dashboard", page)
}

func assetsFS() fs.FS {
	sub, err := fs.Sub(web.App(), "assets")
	if err != nil {
		panic(err)
	}
	return sub
}

// serveIndex 把 Vue 的 index.html 发给浏览器。
// status 正常页面是 200，写错的地址是 404，页面内容都一样，
// Vue 路由会根据地址显示对应页面或「没有这个页面」。
func serveIndex(c *gin.Context, status int) {
	raw, err := fs.ReadFile(web.App(), "index.html")
	if err != nil {
		c.String(http.StatusInternalServerError, "页面文件缺失，请先在 web/ 里执行 npm run build")
		return
	}
	c.Header("Cache-Control", "no-cache")
	c.Data(status, "text/html; charset=utf-8", raw)
}
