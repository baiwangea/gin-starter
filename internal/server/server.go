// Package server 负责把路由、中间件和页面拼成一个可以监听的 Gin 引擎。
//
// 想知道「有哪些地址」，看 New 函数即可。页面和 /api 是两套路由。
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

	r.Use(middleware.RequestID(), middleware.AccessLog(), middleware.Recovery())

	// 样式和脚本。学习时改完要能刷新看到，所以不让浏览器长期缓存。
	static := http.StripPrefix("/static/", http.FileServer(http.FS(web.Static())))
	r.GET("/static/*filepath", func(c *gin.Context) {
		c.Header("Cache-Control", "no-cache")
		static.ServeHTTP(c.Writer, c.Request)
	})

	r.GET("/health", handler.Health)
	registerPages(r)

	h := handler.New(db)
	api := r.Group("/api")
	{
		api.GET("/categories", h.Categories)
		api.GET("/summary", h.Summary)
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
