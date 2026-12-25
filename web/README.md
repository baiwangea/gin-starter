# Vue 数据汇总页

这是 `gin-starter` 里的通用汇总页面。前端是 Vue 3 + Vite + TypeScript，
后端是 Go + Gin，接口在 `internal/handler/dashboard.go`。

## 开发

先启动后端：

```bash
go run ./cmd/server
```

再启动前端开发服务器：

```bash
cd web
npm install
npm run dev
```

浏览器打开 http://127.0.0.1:5173/dashboard/ 。
Vite 会把 `/api` 请求转发到 Gin 的 8080 端口。

## 构建并交给 Gin 提供服务

```bash
cd web
npm install
npm run build
```

构建产物会写到 `../internal/web/dashboard/`。
Go 程序用 `go:embed` 把它打进二进制，所以之后只运行：

```bash
go run ./cmd/server
```

浏览器打开 http://127.0.0.1:8080/dashboard 就能看到 Vue 页面。
改了 Vue 源码以后，要重新 `npm run build`，再重新 `go run`。

## 接口

```text
GET /api/dashboard?scene=ledger&month=2026-12
GET /api/dashboard/export.csv?scene=ledger&month=2026-12
```

`scene` 可以是 `ledger`（真实账本）、`operations`、`sales`、`projects`。
后三个是确定性的示例数据，用来演示这套模板套到别的业务上。

返回结构在 `internal/model/dashboard.go`，前端类型在 `src/types.ts`，两边字段一一对应。
套用到自己的项目时，让后端返回同样的 `kpis / trend / goal / categories / details` 结构即可。

## 动效

- KPI 数字滚动：`@number-flow/vue`
- 第一张 KPI 卡的流光边框：Magic UI 式 CSS
- 加载动画：SpinKit 的 chase
- 入场：tailwindcss-motion 的 preset 思路，用纯 CSS 复刻
- 全部支持深色模式和 `prefers-reduced-motion`
