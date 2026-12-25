// Package web 存放 Vue 前端的构建产物，并在编译时打进程序。
//
// 全部页面（概览、明细、记一笔、月报、汇总）都是 web/ 里的 Vue 单页应用。
// 在 web/ 里执行 npm run build，产物会写到这里的 app/，
// 然后被 //go:embed 打进二进制。部署时只带一个 Go 程序就够了，
// 不用单独带前端文件，也不用在服务器上装 Node。
//
// 改了 Vue 源码想看到效果，要先 npm run build，再重新 go run，
// 因为文件已经编进正在跑的那个进程了。开发时也可以用 npm run dev 热更新。
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:app
var appFiles embed.FS

// App 返回 Vue 构建产物。去掉 app 这一层目录，
// 外面用 / 访问 index.html，用 /assets/... 访问 JS 和 CSS。
func App() fs.FS {
	sub, err := fs.Sub(appFiles, "app")
	if err != nil {
		panic(err)
	}
	return sub
}
