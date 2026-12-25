// Package server 把「哪个网址交给谁」登记好。
//
// Gin 的路由就是一张表：方法 + 路径 → 处理函数。
// r.GET("/health", handler.Health) 的意思是：收到 GET /health 时调用 Health。
// :id 是路径参数，/transactions/12 里的 12 可以用 c.Param("id") 拿到。
//
// 页面和接口是两套地址。页面返回 HTML，/api 返回 JSON。
// 想看全部地址，读 New 函数即可。
package server

import (
	"bytes"
	"log"
	"net/http"
	"strconv"
	"strings"

	"pocket-ledger/internal/handler"
	"pocket-ledger/internal/middleware"
	"pocket-ledger/internal/store"
	"pocket-ledger/internal/web"

	"github.com/gin-gonic/gin"
)

// New 组装路由。
//
// 中间件的注册顺序就是包裹顺序：先注册的包在最外面。
// 访问日志放在 Recovery 外面，这样 panic 被接住之后，日志仍能记下 500。
func New(db *store.SQLite) *gin.Engine {
	r := gin.New()

	// 这个小工具由浏览器直接访问，前面没有 Nginx。
	// 设成 nil 表示不信任 X-Forwarded-For，客户端没法伪造来源 IP。
	if err := r.SetTrustedProxies(nil); err != nil {
		panic(err)
	}

	// Use 注册中间件。每个请求都会先经过它们，再进入具体的处理函数。
	// 先注册的包在外面：日志包住 Recovery，所以就算处理函数 panic，日志也能记下 500。
	r.Use(middleware.RequestID(), middleware.AccessLog(), middleware.Recovery())

	// 样式和脚本。学习时改完要能刷新看到，所以不让浏览器长期缓存。
	static := http.StripPrefix("/static/", http.FileServer(http.FS(web.Static())))
	r.GET("/static/*filepath", func(c *gin.Context) {
		c.Header("Cache-Control", "no-cache")
		static.ServeHTTP(c.Writer, c.Request)
	})

	r.GET("/health", handler.Health)
	registerPages(r)
	registerDashboard(r)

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

	r.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{"ok": false, "error": "接口不存在"})
			return
		}
		writePage(c, http.StatusNotFound, "notfound", web.Page{Name: "notfound", Title: "找不到页面"})
	})
	return r
}

// registerPages 注册给人看的页面。这些地址返回 HTML，不返回 JSON。
//
// /transactions/new 和 /transactions/:id/edit 不会撞车：
// 后者的模式是「一段 /edit」，/transactions/new 对不上这个模式。
func registerPages(r *gin.Engine) {
	r.GET("/", func(c *gin.Context) {
		writePage(c, http.StatusOK, "overview", web.Page{
			Name: "overview", Title: "概览", Script: "overview.js",
		})
	})
	r.GET("/transactions", func(c *gin.Context) {
		writePage(c, http.StatusOK, "transactions", web.Page{
			Name: "transactions", Title: "明细", Script: "transactions.js",
		})
	})
	r.GET("/transactions/new", func(c *gin.Context) {
		writePage(c, http.StatusOK, "entry", web.Page{
			Name: "entry", Title: "记一笔", Script: "entry.js",
		})
	})
	r.GET("/transactions/:id/edit", func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || id <= 0 {
			writePage(c, http.StatusNotFound, "notfound", web.Page{Name: "notfound", Title: "找不到页面"})
			return
		}
		writePage(c, http.StatusOK, "entry", web.Page{
			Name: "entry", Title: "修改", ID: id, Editing: true, Script: "entry.js",
		})
	})
	r.GET("/summary", func(c *gin.Context) {
		writePage(c, http.StatusOK, "summary", web.Page{
			Name: "summary", Title: "月报", Script: "summary.js",
		})
	})
}

// registerDashboard 注册 Vue 通用汇总页。
//
// 源码在 web/（Vue 3 + Vite），构建产物在 internal/web/dashboard，
// 已经用 go:embed 打进二进制。/dashboard 返回 index.html，
// /dashboard/assets/... 返回打包好的 JS 和 CSS。
// 以后 Vue 页面里加了前端路由，刷新时找不到文件就回退到 index.html，
// 让前端路由自己处理，而不是直接 404。
func registerDashboard(r *gin.Engine) {
	files := http.FileServer(http.FS(web.Dashboard()))
	serve := func(c *gin.Context) {
		c.Header("Cache-Control", "no-cache")
		path := strings.TrimPrefix(c.Request.URL.Path, "/dashboard")
		if path == "" || path == "/" {
			c.Request.URL.Path = "/"
			files.ServeHTTP(c.Writer, c.Request)
			return
		}
		// 带扩展名的地址是真文件，例如 /dashboard/assets/index-abc.js。
		// 不带扩展名的是前端路由，回退到 index.html。
		if !strings.Contains(path[strings.LastIndex(path, "/")+1:], ".") {
			c.Request.URL.Path = "/"
		} else {
			c.Request.URL.Path = path
		}
		files.ServeHTTP(c.Writer, c.Request)
	}
	r.GET("/dashboard", serve)
	r.GET("/dashboard/*filepath", serve)
}

func writePage(c *gin.Context, status int, name string, page web.Page) {
	// 先渲染到内存。模板出错时才不会把半截 HTML 和 200 一起发出去。
	var buf bytes.Buffer
	if err := pageTemplates.ExecuteTemplate(&buf, name, page); err != nil {
		log.Printf("render %s: %v", name, err)
		c.String(http.StatusInternalServerError, "页面渲染失败")
		return
	}
	c.Header("Cache-Control", "no-cache")
	c.Data(status, "text/html; charset=utf-8", buf.Bytes())
}

// 模板在进程里只解析一次。
var pageTemplates = web.Templates()
