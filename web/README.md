# Vue 前端

`gin-starter` 的全部页面都是这里的 Vue 3 + Vite + TypeScript 单页应用，
后端是 Go + Gin。页面地址和重构前保持一致，旧书签还能用。

| 地址 | 页面 | 源码 |
| --- | --- | --- |
| `/` | 概览：结余、收入、支出、分类、最近 5 笔 | `src/views/OverviewView.vue` |
| `/transactions` | 明细：搜索、按类型和分类筛选、分页、删除确认 | `src/views/TransactionsView.vue` |
| `/transactions/new` | 记一笔：分类点选、快捷金额、保存并再记一笔 | `src/views/EntryView.vue` |
| `/transactions/:id/edit` | 改这笔记账 | `src/views/EntryView.vue` |
| `/summary` | 月报：收入和支出按分类拆开看 | `src/views/SummaryView.vue` |
| `/dashboard` | 通用数据汇总：KPI、趋势图、目标环、分类占比、明细 | `src/views/DashboardView.vue` |

共用部分在 `src/components/`（KPI 卡、趋势图、月份选择、账目行、分类条、加载动画），
接口调用统一在 `src/api.ts`，类型在 `src/types.ts`，月份逻辑在 `src/useMonth.ts`。
月份放在地址栏 `?month=2026-12` 里，在几个页面之间切换时保持同一个月。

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

浏览器打开 http://127.0.0.1:5173 。Vite 会把 `/api` 请求转发到 Gin 的 8080 端口。

## 构建并交给 Gin 提供服务

```bash
cd web
npm install
npm run build
```

构建产物会写到 `../internal/web/app/`。Go 程序用 `go:embed` 把它打进二进制，
所以之后只运行后端，全部页面都能打开：

```bash
go run ./cmd/server
# 浏览器打开 http://127.0.0.1:8080
```

改了 Vue 源码以后，要重新 `npm run build`，再重新 `go run`。

## 接口

账本接口见项目根目录 README。汇总页接口：

```text
GET /api/dashboard?scene=ledger&month=2026-12
GET /api/dashboard/export.csv?scene=ledger&month=2026-12
```

`scene` 可以是 `ledger`（真实账本）、`operations`、`sales`、`projects`。
后三个是确定性的示例数据，用来演示汇总模板套到别的业务上。
返回结构在 `internal/model/dashboard.go`，前端类型在 `src/types.ts`，两边字段一一对应。
套用到自己的项目时，让后端返回同样的 `kpis / trend / goal / categories / details` 结构即可。

## 动效

- KPI 和结余数字滚动：`@number-flow/vue`
- 第一张 KPI 卡的流光边框：Magic UI 式 CSS
- 加载动画：SpinKit 的 chase
- 入场和页面切换：tailwindcss-motion 的 preset 思路，用纯 CSS 复刻
- 全部支持深色模式和 `prefers-reduced-motion`

## 交互方式

页面尽量少跳页，操作分工是固定的：

- **记账、改账**：弹窗（顶部按钮、右下角悬浮 ＋、手机底部导航、快捷键 `N` 都能开），保存后当前页面自动刷新
- **账目详情**：右侧抽屉，点任意一笔打开，里面可以修改、复制一笔到今天、删除
- **分类明细**：概览和月报点分类，弹窗下钻看这个分类的每一笔
- **危险操作**：确认弹窗；删除后右下角 Toast 带「撤销」，批量删除也能撤销
- **找功能**：`⌘K` / `Ctrl K` 命令面板，搜页面和动作，上下键加回车
- **筛选**：明细页高级筛选浮层（分类、排序、每页笔数），已选条件以标签显示，点 × 移除
- **月份**：左右箭头切月，点月份打开年月网格弹窗
- **金额计算器**：记账表单里算合单，例如 `36.5+12+8`
- **主题**：顶部按钮切换自动、浅色、深色，选择记在浏览器里
- 加载时是骨架屏，手机端有底部导航，`Esc` 关闭弹窗和抽屉，`?` 看快捷键帮助
