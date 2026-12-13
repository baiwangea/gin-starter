// Package web 存放页面模板和静态文件，并在编译时打进二进制。
//
// 多个页面共用同一份导航和样式，所以用 html/template，而不是各写一份完整 HTML。
// 模板里的 {{.Name}} 用来标出当前在哪个页面。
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
