// Package web 存放页面模板、CSS 和 JS，并在编译时打进程序。
//
// //go:embed 下面那一行变量，会在编译时把匹配的文件收进二进制。
// 因此换一个目录执行 go run，也不用旁边真的有 html 文件。
// 改了页面想看到效果，要重新 go run，因为文件已经编进正在跑的那个进程了。
//
// 多个页面共用同一份导航，所以用 html/template，而不是每个页面复制一整份 HTML。
// 模板里的 {{.Name}} 会换成传进去的 Page.Name。它在服务器上替换，到了浏览器里已经是普通 HTML。
package web

import (
	"embed"
	"html/template"
	"io/fs"
)

//go:embed templates/*.html
var templateFiles embed.FS

//go:embed static/*
var staticFiles embed.FS

// dashboardFiles 是 Vue 汇总页的构建产物，源码在项目根目录的 web/。
// 在 web/ 里执行 npm run build，产物会写到这里的 dashboard/，
// 然后和其它页面一样被 go:embed 打进二进制，部署时不用单独带前端文件。
//
//go:embed all:dashboard
var dashboardFiles embed.FS

// Page 是渲染模板时塞进去的数据。字段名要和模板里的 .Name、.Title 对得上。
type Page struct {
	// Name 是页面标识：overview、transactions、entry、summary、notfound。
	Name string
	// Title 出现在浏览器标签上。
	Title string
	// ID 只在「修改一笔」时有值，新建时是 0。
	ID int64
	// Editing 为 true 时，导航高亮「明细」而不是「记一笔」。
	Editing bool
	// Script 是这个页面额外需要的脚本文件名，例如 overview.js。空字符串表示不需要。
	Script string
}

// Templates 解析全部页面。文件写错时这里会直接 panic，程序起不来，比运行到一半才发现好。
func Templates() *template.Template {
	return template.Must(template.ParseFS(templateFiles, "templates/*.html"))
}

// Static 返回 CSS 和 JS。去掉 static 这一层目录，外面才能用 /static/app.css 访问到 app.css。
func Static() fs.FS {
	sub, err := fs.Sub(staticFiles, "static")
	if err != nil {
		panic(err)
	}
	return sub
}

// Dashboard 返回 Vue 汇总页的构建产物。去掉 dashboard 这一层目录，
// 外面用 /dashboard/ 访问 index.html，用 /dashboard/assets/... 访问 JS 和 CSS。
func Dashboard() fs.FS {
	sub, err := fs.Sub(dashboardFiles, "dashboard")
	if err != nil {
		panic(err)
	}
	return sub
}
