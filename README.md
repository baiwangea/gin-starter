# 口袋记账

一个用 [Gin](https://github.com/gin-gonic/gin) 写的个人记账小工具：在浏览器里记下收入和支出，按月份看钱花在哪。数据存在本机 SQLite 文件里，不需要单独安装数据库。

适合第一次把 Gin 写成一个完整项目的人。代码里的注释说明「为什么这样写」，不只是复述那一行在做什么。

## 运行

需要 Go 1.22 或更高版本。

```bash
go run ./cmd/server
```

浏览器打开 http://127.0.0.1:8080 。第一次启动会在空数据库里放几笔示例数据，可以直接点修改、删除、筛选。

换端口、换数据库位置，或不要示例数据：

```bash
PORT=8081 DB_PATH=data/my.db SEED=0 go run ./cmd/server
```

`Ctrl+C` 会等已经进来的请求处理完再退出。

跑测试：

```bash
go test ./...
```

## 页面

页面是单独的地址，不是在一个页面里把所有功能叠在一起。月份会写在 `?month=2026-12` 里，从概览点进明细时还是同一个月。

| 地址 | 页面 |
| --- | --- |
| `/` | 概览：结余、分类、最近五笔 |
| `/transactions` | 明细：筛选、翻页、删除 |
| `/transactions/new` | 记一笔 |
| `/transactions/12/edit` | 修改第 12 笔 |
| `/summary` | 月报：支出和收入分开看 |

样式在 `internal/web/static/app.css`，每个页面的脚本是同目录下的 `overview.js`、`transactions.js`、`entry.js`、`summary.js`。导航由 `templates/head.html` 共用。

清空重来：停掉程序，删除 `data/ledger.db`，再启动。空库会重新写入示例数据。`SEED=0` 时不写。

## 建议阅读顺序

1. `cmd/server/main.go`：怎么启动，怎么在退出时把数据库关掉
2. `internal/server/server.go`：有哪些 URL，中间件的顺序
3. `internal/handler/handler.go`：请求怎么变成一次数据库操作，错误怎么变成 400 / 404 / 500
4. `internal/model`：金额为什么用「分」，日期和分类怎么校验
5. `internal/store/sqlite.go`：SQL 怎么写才不会被注入
6. `internal/web`：页面模板，以及每个页面怎么调用接口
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
internal/response           统一的 JSON 外形
internal/web               页面模板、样式和脚本（编译进二进制）
```

## HTTP 接口

成功时：

```json
{"ok": true, "data": {}}
```

失败时：

```json
{"ok": false, "error": "金额最多保留两位小数"}
```

| 方法 | 路径 | 作用 |
| --- | --- | --- |
| GET | `/health` | 进程是否还活着 |
| GET | `/api/categories` | 收入、支出的分类 |
| GET | `/api/summary?month=2026-12` | 某月合计。不传 month 就是当前月 |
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

| 变量 | 默认 | 含义 |
| --- | --- | --- |
| `PORT` | `8080` | 监听端口 |
| `DB_PATH` | `data/ledger.db` | SQLite 文件 |
| `SEED` | `1` | 设成 `0` 则不写入示例数据 |
| `GIN_MODE` | `debug` | 设成 `release` 关掉启动时的路由表 |

## 可以自己改的练习

1. 在 `internal/model/transaction.go` 加一个分类「通讯」，页面下拉框会跟着变，因为分类来自接口。
2. 拒绝「日期晚于今天」的账。改 `Normalize`，并补一个测试。
3. 加一个 `GET /api/transactions.csv`，把当前筛选结果导出成表格。
4. 给 `/api` 加一个简单口令：请求头里没有 `X-Token` 就返回 401。页面里的 `fetch` 也要带上。
