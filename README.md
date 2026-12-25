# 口袋记账

一个用 [Gin](https://github.com/gin-gonic/gin) 写的个人记账小工具：在浏览器里记下收入和支出，按月份看钱花在哪。数据存在本机 SQLite 文件里，不需要单独安装数据库。

适合第一次写 Go 和 Gin 的人。注释按这个前提来写：遇到 `defer`、指针、`c.JSON`、结构体标签、SQL 里的 `?`，都会停下来说明它是什么、为什么要这样写。建议从 `cmd/server/main.go` 文件开头的阅读顺序看起。

## 运行

需要 Go 1.22 或更高版本。

```bash
go run ./cmd/server
```

浏览器打开 http://127.0.0.1:8080 。第一次启动会在空数据库里放几笔示例数据，可以直接点修改、删除、筛选。

端口、数据库位置和示例数据写在项目根目录的 `.env` 里。仓库里只提交 `.env.example`，本地文件用它复制一份：

```bash
cp .env.example .env
```

`.env` 里的 `APP_ENV` 标明现在是哪套环境：`local` 本地、`test` 测试、`production` 线上，也可以直接写「本地」「测试」「线上」。没写时按本地。启动日志会打出「当前环境：本地」。

改完 `.env` 要重新 `go run`。`.env` 里写了的项会盖过终端里已经 `export` 的同名变量，避免旧的机器人令牌残留。临时改端口直接改 `.env` 里的 `PORT`。

`Ctrl+C` 会等已经进来的请求处理完再退出。

跑测试：

```bash
go test ./...
```

清空重来：停掉程序，删除 `data/ledger.db`，再启动。空库会重新写入示例数据。`SEED=0` 时不写。

## Vue 前端

全部页面都是 Vue 3 + Vite + TypeScript 写的单页应用：概览、明细、记一笔、
月报和通用数据汇总（`/dashboard`，KPI 卡片、趋势图、目标环、分类占比和明细列表）。
后端接口是 Gin 的 `/api/...`，汇总页默认读真实账本，也可以切到产品运营、销售、
项目三个示例场景，看这套模板套到别的业务上长什么样。

直接运行后端就能打开全部页面，因为 Vue 的构建产物已经放在 `internal/web/app/`，
并用 `go:embed` 打进程序：

```bash
go run ./cmd/server
# 浏览器打开 http://127.0.0.1:8080
```

改 Vue 源码时，源码在 `web/`，页面在 `web/src/views/`。
开发时先启动后端，再启动 Vite 热更新：

```bash
cd web
npm install
npm run dev
# 浏览器打开 http://127.0.0.1:5173
```

改完重新构建，产物会写回 `internal/web/app/`，然后重新 `go run`：

```bash
cd web
npm run build
```

前端结构和接口说明见 `web/README.md`。汇总页数据结构在
`internal/model/dashboard.go`，前端类型在 `web/src/types.ts`，两边字段一一对应。

## Telegram 机器人

代码在 `internal/telegram`。它和网页读写同一本 SQLite 账。`TELEGRAM_BOT_TOKEN` 留空时，机器人不启动，网站照常可用。

1. 在 Telegram 搜索 `@BotFather`，发送 `/newbot`，按提示拿到 token。
2. 把 token 填进 `.env` 的 `TELEGRAM_BOT_TOKEN`。
3. 重新 `go run ./cmd/server`。终端出现 `Telegram 机器人已启动：@你的机器人名` 就可以聊天了。
4. 给机器人发 `/whoami`，把数字填进 `TELEGRAM_CHAT_ID`，再重启。之后别人就不能往你的账本里记账。

机器人启动时会调用 Telegram 的 `setMyCommands`，把命令登记到输入框左边的菜单。菜单名只能是小写英文，所以菜单里是 `/add`，不是 `/记`。改完要重新 `go run`，再重新打开和机器人的聊天才能看到。

聊天里可以这样记：

```text
/记 支出 18.50 餐饮 午餐
支出 18.50 餐饮 午餐
/list
/summary
```

开发时用的是长轮询：程序自己去问 Telegram 有没有新消息，不需要公网地址。

## 部署

上线只需要一个二进制和一本 SQLite 账本。页面已经用 `go:embed` 打进程序，服务器上不用装 Node，也不用再跑前端。

打包必须先构建页面，再编译 Go。顺序反了，二进制里仍是旧页面。

```bash
cd web
npm install
npm run build
cd ..

# 在 Mac 上打 Linux 包。服务器本身是 Linux 时，去掉 GOOS 和 GOARCH。
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o pocket-ledger ./cmd/server
```

`npm run build` 把页面写进 `internal/web/app/`，`go build` 再编进 `pocket-ledger`。数据库驱动是纯 Go 的 `modernc.org/sqlite`，所以 `CGO_ENABLED=0` 可以交叉编译，服务器上也不用装 C 编译器。

把可执行文件放到它自己的目录。程序只在**当前工作目录**找 `.env`，`DB_PATH` 也是相对这个目录。

```text
/opt/pocket-ledger/
├── pocket-ledger
├── .env
└── data/ledger.db
```

服务器上的 `.env` 用 `.env.example` 复制一份再改。上线时把 `APP_ENV` 改成 `production`（或 `线上`）。这项没单独写时，程序会只听 `127.0.0.1`、不灌示例账，并把 `GIN_MODE` 当作 `release`。写明了的值仍然以文件为准：

```bash
APP_ENV=production
HTTP_HOST=127.0.0.1
PORT=8080
PUBLIC_URL=https://ledger.example.com
DB_PATH=data/ledger.db
SEED=0
GIN_MODE=release
TRUSTED_PROXIES=127.0.0.1
TELEGRAM_BOT_TOKEN=
TELEGRAM_CHAT_ID=
```

`SEED=0` 避免空库被写入示例账。`GIN_MODE=release` 关掉启动时的路由表。机器人令牌留空就不启机器人。要启的话，同一个 token 只能跑一个进程，因为用的是长轮询；服务器需要能主动访问 Telegram，不需要公网回调地址。

用 systemd 拉起来时，`WorkingDirectory` 必须是上面这个目录，否则读不到 `.env`，账本也会写到别的地方：

```ini
[Service]
WorkingDirectory=/opt/pocket-ledger
ExecStart=/opt/pocket-ledger/pocket-ledger
Restart=on-failure
```

启动后访问 `http://服务器:8080`。网页和 `/api` 没有登录，任何人能打开这个端口就能看账、改账。自己用时不要把 8080 直接暴露到公网，放到本机或内网，再用 Caddy、Nginx 做 HTTPS 反代。账本就是 `data/ledger.db` 这一个文件，停掉进程后拷走即可备份。

## 架构与流程

这个项目是一个 Gin 进程。浏览器先拿到 Vue 单页应用，页面再请求 `/api`，接口校验后读写本机的 SQLite 文件。

```mermaid
flowchart TD
  browser[浏览器]
  gin[Gin 路由]
  pages[Vue 单页应用]
  static[打包好的 JS 和 CSS]
  api[handler]
  model[model 校验]
  store[store SQL]
  db[(data/ledger.db)]

  browser -->|"打开 / 或 /transactions"| gin
  gin --> pages
  pages -->|"HTML"| browser
  browser -->|"/assets/..."| static
  static --> browser
  browser -->|"fetch /api/..."| gin
  gin --> api
  api --> model
  api --> store
  store --> db
  api -->|"JSON"| browser
```

### 启动

`cmd/server/main.go` 按这个顺序把进程拉起来：

1. `config.Load()` 读 `.env`。环境、端口、数据库、日志和机器人都在这里，缺了的项用默认值。
2. `store.Open()` 打开 SQLite，没有表就建表。
3. 数据库是空的，并且 `SEED` 不是 `0` 时，写入几笔示例账。
4. `server.New(db)` 把数据库交给路由。
5. `ListenAndServe` 开始接请求。
6. 按下 Ctrl+C 后，先等已经进来的请求结束，再关闭数据库。

### 每个请求先经过中间件

所有请求都会依次经过三层：

1. `RequestID`：给这次请求一个编号，写进响应头 `X-Request-ID`。
2. `AccessLog`：请求结束后记一行方法、路径、状态码和耗时。
3. `Recovery`：处理函数如果 panic，接住它，返回 JSON 错误，进程继续运行。

之后才按地址分发。

### 页面和接口是两条路

页面地址返回同一份 Vue 的 `index.html`，接口地址返回 JSON。打开页面时，服务端不查账。浏览器拿到页面后，再请求 `/assets/` 下面打包好的 JS 和 CSS，Vue 路由根据地址栏决定显示概览、明细、记一笔、月报还是汇总。页面用 `fetch` 调 `/api`，把返回的数据填进页面。刷新任何页面地址都不会 404，因为 Gin 会把这些地址都交给 Vue。

月份放在地址栏的 `?month=2026-12` 里，所以从概览点到明细时，还是同一个月。

| 地址 | 返回 | 作用 |
| --- | --- | --- |
| `/` | HTML | 概览：结余、分类、最近五笔 |
| `/transactions` | HTML | 明细：筛选、翻页、删除 |
| `/transactions/new` | HTML | 记一笔 |
| `/transactions/:id/edit` | HTML | 修改一笔，例如 `/transactions/12/edit` |
| `/summary` | HTML | 月报：支出和收入分开看 |
| `/dashboard` | HTML | Vue 通用汇总页：KPI、趋势图、分类占比、明细 |
| `/assets/...` | CSS / JS | Vue 打包后的样式和脚本，文件名带哈希 |
| `/api/...` | JSON | 真正读写账本 |
| `/health` | JSON | 确认进程还活着 |

前端源码在 `web/src/`：`views/` 是五个页面，`components/` 是共用组件，`api.ts` 统一调接口，`style.css` 是全站样式。构建产物在 `internal/web/app/`，用 `go:embed` 打进程序，在别的目录执行 `go run` 也能打开页面。

### 一次「记一笔」怎么走完

以在 `/transactions/new` 点「记下」为例：

1. Vue 的记一笔页面（`web/src/views/EntryView.vue`）把表单收成 JSON，`POST /api/transactions`。金额字段是字符串，例如 `"12.50"`。
2. `handler.Create` 读出 JSON。格式不对时直接返回 400。
3. `model.Normalize` 做校验：类型、金额、分类、日期、备注。金额在这里从「元」换成整数「分」，`12.50` 变成 `1250`。
4. 校验失败时，`Normalize` 返回一句中文。`Create` 看到这句话不是空的，就用 `c.JSON` 返回 400。页面把 `error` 显示出来。
5. 校验通过后，`store.Create` 用带 `?` 的 SQL 写入 `transactions` 表。
6. 成功时返回 201，形状是 `{"ok": true, "data": ...}`。
7. 页面跳到 `/transactions?month=...`，明细页再请求列表接口，把新账显示出来。

读列表、看月报、修改、删除走的是同一条链，只是 handler 和 SQL 不同。记录不存在时返回 404。数据库出错时，细节只写进服务器日志，页面看到的是「服务器内部错误」。

数据只存在本机的 `data/ledger.db`。刷新页面不会丢，因为页面本身不存账，每次打开都重新向 `/api` 要。

### 各层各自负责什么

| 位置 | 负责 |
| --- | --- |
| `cmd/server` | 启动、关闭、把各部分接起来 |
| `internal/config` | 环境变量 |
| `internal/server` | 有哪些 URL，页面路由和 `/api` 路由 |
| `internal/handler` | 读请求、决定状态码、调用校验和存储 |
| `internal/model` | 金额、日期、分类是否合法 |
| `internal/store` | SQL 和 SQLite 文件 |
| `web` | Vue 前端源码：页面、组件、样式 |
| `internal/web` | Vue 构建产物，编译进二进制 |
| `internal/telegram` | Telegram 长轮询机器人，和网页共用账本 |
| `internal/middleware` | 请求编号、访问日志、接住 panic |

## 建议阅读顺序

1. `cmd/server/main.go`：怎么启动，怎么在退出时把数据库关掉
2. `internal/server/server.go`：有哪些 URL，中间件的顺序
3. `internal/handler/handler.go`：请求怎么变成一次数据库操作，错误怎么变成 400 / 404 / 500
4. `internal/model`：金额为什么用「分」，日期和分类怎么校验
5. `internal/store/sqlite.go`：SQL 怎么写才不会被注入
6. `web/src`：Vue 页面，以及每个页面怎么调用接口
7. `internal/server/server_test.go`：用测试把上面的接口串起来点一遍

## 目录

```text
cmd/server/main.go          程序入口
internal/config             环境变量
internal/server             路由
internal/handler            HTTP 处理
internal/model              校验和金额
internal/store              SQLite
internal/middleware         请求号、访问日志、接住 panic
web                         Vue 前端源码（页面、组件、样式）
internal/web                Vue 构建产物（编译进二进制）
internal/telegram           Telegram 机器人命令和长轮询
```

## HTTP 接口

接口在 `internal/handler/handler.go` 里直接调用 `c.JSON`。成功和失败各有一个小函数 `jsonOK`、`jsonFail`，打开就能看到发出去的内容。

校验函数（例如 `Normalize`）返回一句中文。空字符串表示通过，有字就原样放进 `error`。

成功时：

```json
{"ok": true, "data": {}}
```

失败时状态码是 400、404 或 500：

```json
{"ok": false, "error": "金额最多保留两位小数"}
```

| 方法 | 路径 | 作用 |
| --- | --- | --- |
| GET | `/health` | 进程是否还活着 |
| GET | `/api/categories` | 收入、支出的分类 |
| GET | `/api/summary?month=2026-12` | 某月合计。不传 month 就是当前月 |
| GET | `/api/dashboard?scene=ledger&month=2026-12` | Vue 汇总页数据。scene 可选 ledger、operations、sales、projects |
| GET | `/api/dashboard/export.csv?scene=ledger&month=2026-12` | 导出汇总明细 CSV |
| GET | `/api/transactions` | 明细。可用 `type`、`category`、`from`、`to`、`q`、`page`、`page_size` |
| POST | `/api/transactions` | 记一笔 |
| GET | `/api/transactions/:id` | 读一笔 |
| PUT | `/api/transactions/:id` | 整笔修改，要带上全部字段 |
| DELETE | `/api/transactions/:id` | 删除 |

记一笔的例子：

```bash
curl -s http://127.0.0.1:8080/api/transactions \
  -H 'Content-Type: application/json' \
  -d '{"type":"支出","amount_yuan":"18.50","category":"餐饮","note":"午餐","occurred_on":"2026-12-13"}'
```

`type` 可以写 `expense` / `income`，也可以写「支出」/「收入」。`amount_yuan` 是字符串，不要写成 JSON 数字。

`from` 和 `to` 都包含当天。月汇总用的是「本月 1 日算起，下月 1 日不算」的区间，这样不用关心这个月有多少天。

## 几个故意这样设计的点

- **金额用整数「分」保存。** `18.50` 元在数据库里是 `1850`。浮点数会让账对不齐。
- **记账日期是 `YYYY-MM-DD` 字符串。** 这种格式按字符串排序就是按时间排序。它和「写入数据库的时间」不是一回事。
- **SQL 只用 `?` 占位符。** 用户输入的备注、分类不会拼进 SQL 句子。
- **校验放在 `model`，不散落在每个接口里。** HTTP 层只决定状态码。
- **SQLite 用纯 Go 驱动 `modernc.org/sqlite`。** 不用安装 C 编译器。驱动名是 `sqlite`，不是很多旧教程里的 `sqlite3`。
- **页面用 `go:embed` 打进程序。** 在别的目录执行 `go run` 也能打开首页。

## 环境变量

启动时先读根目录的 `.env`，没写的项再用 `internal/config/config.go` 里的默认值。`.env` 不提交，`.env.example` 是模板。`.env` 里写了的名字会盖过终端里已经导出的同名变量。`APP_ENV=production` 时，`HTTP_HOST`、`SEED`、`GIN_MODE` 没写就用「线上没写时」那一列；写了就仍用文件里的值。

| 变量 | 本地没写时 | 线上没写时 | 含义 |
| --- | --- | --- | --- |
| `APP_ENV` | `local` | 同左 | `local` 本地、`test` 测试、`production` 线上。也可以写「本地」「测试」「线上」 |
| `HTTP_HOST` | 所有网卡 | `127.0.0.1` | 监听地址。`0.0.0.0` 表示所有网卡 |
| `PORT` | `8080` | `8080` | 监听端口，1 到 65535 |
| `PUBLIC_URL` | 按监听地址拼 | 同左 | 启动日志里给浏览器打开的地址，例如 `https://ledger.example.com` |
| `DB_PATH` | `data/ledger.db` | 同左 | SQLite 文件 |
| `SEED` | `1` | `0` | `0` 不写入示例数据 |
| `GIN_MODE` | `debug` | `release` | `release` 关掉启动时的路由表 |
| `ACCESS_LOG` | `1` | `1` | `0` 不记录每一条访问 |
| `HTTP_READ_HEADER_TIMEOUT` | `5` | `5` | 请求头超时，秒，1 到 120 |
| `HTTP_SHUTDOWN_TIMEOUT` | `5` | `5` | Ctrl+C 后再等多久，秒，1 到 120 |
| `TRUSTED_PROXIES` | 空 | 空 | 可信反向代理的 IP 或网段，逗号分隔。空表示不信任 `X-Forwarded-For` |
| `TELEGRAM_BOT_TOKEN` | 空 | 空 | BotFather 给的令牌。空则不启动机器人 |
| `TELEGRAM_CHAT_ID` | 空 | 空 | 只允许这个聊天记账。空则不限制 |
| `TELEGRAM_POLL_TIMEOUT` | `30` | `30` | 长轮询一次最多等多少秒，1 到 50 |

## 可以自己改的练习

1. 在 `internal/model/transaction.go` 加一个分类「通讯」，页面分类选项会跟着变，因为分类来自接口。
2. 拒绝「日期晚于今天」的账。改 `Normalize`，并补一个测试。
3. 加一个 `GET /api/transactions.csv`，把当前筛选结果导出成表格。
4. 给 `/api` 加一个简单口令：请求头里没有 `X-Token` 就返回 401。页面里的 `fetch` 也要带上。
