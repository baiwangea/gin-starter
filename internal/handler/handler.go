// Package handler 处理 /api 下面的请求。页面 HTML 不在这里，在 internal/server。
//
// 第一次读，只看 Create，再看文件末尾的 jsonOK / jsonFail。其他接口是同一套步骤。
//
// 一个接口固定四步：
//  1. 从请求里取出数据（JSON 正文，或 URL 里的 id、查询参数）
//  2. 让 model 检查。不通过时它返回一句中文，这里立刻 jsonFail 并 return
//  3. 调用 db 读写 SQLite
//  4. jsonOK 把结果写成 JSON
//
// c *gin.Context 是「当前这一次 HTTP 请求」。读参数、写状态码、写 JSON，都通过它。
// (h *Handler) 是方法接收者：h.db 就是启动时放进来的数据库。
// 前面的 * 表示传的是指针。这样函数里用的是同一份数据库，不是复制出一份。
package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"pocket-ledger/internal/middleware"
	"pocket-ledger/internal/model"
	"pocket-ledger/internal/store"

	"github.com/gin-gonic/gin"
)

// Handler 身上带着数据库，每个接口都是它的方法。
type Handler struct {
	db *store.SQLite
}

// New 创建接口处理器。
func New(db *store.SQLite) *Handler {
	return &Handler{db: db}
}

// Health 用来确认进程还活着。
func Health(c *gin.Context) {
	jsonOK(c, http.StatusOK, gin.H{"service": "pocket-ledger"})
}

// Categories 返回收支分类。页面的下拉框用这份数据。
func (h *Handler) Categories(c *gin.Context) {
	jsonOK(c, http.StatusOK, gin.H{
		"expense": model.ExpenseCategories,
		"income":  model.IncomeCategories,
	})
}

// Create 记一笔。成功时状态码是 201（Created），表示「新资源已经建好」。
// 查询类接口用 200 就够了。
func (h *Handler) Create(c *gin.Context) {
	// ShouldBindJSON 按结构体上的 `json:"..."` 标签，把请求体填进 in。
	// &in 是 in 的地址。函数要修改调用方的变量时，Go 需要地址，不能只传一份拷贝。
	// 正文不是 JSON，或者 amount_yuan 写成了数字而不是字符串，都会进这个 if。
	var in model.TransactionInput
	if err := c.ShouldBindJSON(&in); err != nil {
		jsonFail(c, http.StatusBadRequest, `请求格式不正确。amount_yuan 请传字符串，例如 "12.50"`)
		return // 已经写过响应，必须 return，否则还会继续往下执行
	}

	// msg 是给用户看的中文。空字符串表示检查通过。
	// 400 Bad Request：请求内容有问题，不是服务器坏了。
	tx, msg := model.Normalize(in)
	if msg != "" {
		jsonFail(c, http.StatusBadRequest, msg)
		return
	}

	// c.Request.Context() 跟着这次 HTTP 请求。浏览器中途断开时，数据库查询也会停。
	saved, err := h.db.Create(c.Request.Context(), tx)
	if err != nil {
		dbFail(c, err)
		return
	}
	// View 补上「支出/收入」和「12.50」这种给人看的字段，再写进 data。
	jsonOK(c, http.StatusCreated, model.View(saved))
}

// Get 读取一笔。步骤和 Create 相同：先取 id，再查数据库，最后 jsonOK。
// 差别只是这里没有请求体。
func (h *Handler) Get(c *gin.Context) {
	id, msg := parseID(c)
	if msg != "" {
		jsonFail(c, http.StatusBadRequest, msg)
		return
	}
	tx, err := h.db.Get(c.Request.Context(), id)
	if err != nil {
		dbFail(c, err)
		return
	}
	jsonOK(c, http.StatusOK, model.View(tx))
}

// Update 整笔覆盖。修改时要带上全部字段。
func (h *Handler) Update(c *gin.Context) {
	id, msg := parseID(c)
	if msg != "" {
		jsonFail(c, http.StatusBadRequest, msg)
		return
	}

	var in model.TransactionInput
	if err := c.ShouldBindJSON(&in); err != nil {
		jsonFail(c, http.StatusBadRequest, `请求格式不正确。amount_yuan 请传字符串，例如 "12.50"`)
		return
	}
	tx, msg := model.Normalize(in)
	if msg != "" {
		jsonFail(c, http.StatusBadRequest, msg)
		return
	}

	saved, err := h.db.Update(c.Request.Context(), id, tx)
	if err != nil {
		dbFail(c, err)
		return
	}
	jsonOK(c, http.StatusOK, model.View(saved))
}

// Delete 删除一笔。
func (h *Handler) Delete(c *gin.Context) {
	id, msg := parseID(c)
	if msg != "" {
		jsonFail(c, http.StatusBadRequest, msg)
		return
	}
	if err := h.db.Delete(c.Request.Context(), id); err != nil {
		dbFail(c, err)
		return
	}
	jsonOK(c, http.StatusOK, gin.H{"deleted": true, "id": id})
}

// List 按类型、分类、日期和备注筛选，并分页。
func (h *Handler) List(c *gin.Context) {
	filter, msg := model.ParseListFilter(c.Request.URL.Query())
	if msg != "" {
		jsonFail(c, http.StatusBadRequest, msg)
		return
	}
	items, total, err := h.db.List(c.Request.Context(), filter)
	if err != nil {
		dbFail(c, err)
		return
	}
	views := make([]model.TransactionView, 0, len(items))
	for _, item := range items {
		views = append(views, model.View(item))
	}
	jsonOK(c, http.StatusOK, gin.H{
		"items":     views,
		"total":     total,
		"page":      filter.Page,
		"page_size": filter.PageSize,
	})
}

// Summary 返回某个月的收入、支出、结余，以及每个分类的合计。
func (h *Handler) Summary(c *gin.Context) {
	month, msg := model.ParseMonth(c.Query("month"), time.Now())
	if msg != "" {
		jsonFail(c, http.StatusBadRequest, msg)
		return
	}
	sum, err := h.db.Summarize(c.Request.Context(), month.Start, month.End)
	if err != nil {
		dbFail(c, err)
		return
	}

	categories := make([]gin.H, 0, len(sum.Categories))
	count := 0
	for _, row := range sum.Categories {
		label := "支出"
		if row.Type == model.TypeIncome {
			label = "收入"
		}
		categories = append(categories, gin.H{
			"type":        row.Type,
			"type_label":  label,
			"category":    row.Category,
			"total_cents": row.TotalCents,
			"total_yuan":  model.FormatYuan(row.TotalCents),
			"count":       row.Count,
		})
		count += row.Count
	}
	balance := sum.IncomeCents - sum.ExpenseCents
	jsonOK(c, http.StatusOK, gin.H{
		"month":         month.Label,
		"income_cents":  sum.IncomeCents,
		"expense_cents": sum.ExpenseCents,
		"balance_cents": balance,
		"income_yuan":   model.FormatYuan(sum.IncomeCents),
		"expense_yuan":  model.FormatYuan(sum.ExpenseCents),
		"balance_yuan":  model.FormatYuan(balance),
		"count":         count,
		"by_category":   categories,
	})
}

// parseID 读取路径里的数字，例如 /api/transactions/12 里的 12。
// c.Param("id") 来自路由 /transactions/:id 里那个冒号名字。
// 第二个返回值是给用户看的中文。空字符串表示这个 id 合法。
func parseID(c *gin.Context) (int64, string) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, "id 必须是正整数"
	}
	return id, ""
}

// jsonOK 把成功结果写成 JSON。c.JSON 会设置 Content-Type，并立刻把内容交给浏览器。
// status 是 HTTP 状态码：200 表示成功，201 表示新建成功。
// gin.H 就是 map[string]any，用来临时拼一个 JSON 对象。字段名要和页面里读的名字一致。
//
//	{"ok": true, "data": { ... }}
func jsonOK(c *gin.Context, status int, data any) {
	c.JSON(status, gin.H{
		"ok":   true,
		"data": data,
	})
}

// jsonFail 把失败原因写成 JSON。message 应该是人能看懂的中文，不要把 SQL 原文放进去。
//
//	{"ok": false, "error": "金额必须大于 0"}
//
// 常见状态码：400 输入不合法，404 找不到这条记录，500 服务器自己出了故障。
func jsonFail(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{
		"ok":    false,
		"error": message,
	})
}

// dbFail 把数据库错误分成两类。
// errors.Is 用来判断 err 是不是某一种已知错误，中间被 fmt.Errorf 包过一层也认得出。
func dbFail(c *gin.Context, err error) {
	if errors.Is(err, store.ErrNotFound) {
		jsonFail(c, http.StatusNotFound, "这条记录不存在，可能已经删除了")
		return
	}
	// 真实原因只写进服务器日志，响应用一句固定的话，避免把内部细节暴露给浏览器。
	log.Printf("request_id=%s path=%s err=%v", middleware.ID(c), c.Request.URL.Path, err)
	jsonFail(c, http.StatusInternalServerError, "服务器内部错误")
}
