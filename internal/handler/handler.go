// Package handler 处理 /api 下面的请求。
//
// 读起来按这个顺序：先看 Create，再看文件末尾的 jsonOK / jsonFail。
// 校验不通过时，model 直接返回一句中文，这里用 jsonFail 写给浏览器。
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

// Create 记一笔。成功时状态码是 201。
func (h *Handler) Create(c *gin.Context) {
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

	saved, err := h.db.Create(c.Request.Context(), tx)
	if err != nil {
		dbFail(c, err)
		return
	}
	jsonOK(c, http.StatusCreated, model.View(saved))
}

// Get 读取一笔。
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

func parseID(c *gin.Context) (int64, string) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, "id 必须是正整数"
	}
	return id, ""
}

// jsonOK 写出成功响应：{"ok": true, "data": ...}
func jsonOK(c *gin.Context, status int, data any) {
	c.JSON(status, gin.H{
		"ok":   true,
		"data": data,
	})
}

// jsonFail 写出失败响应：{"ok": false, "error": "原因"}
func jsonFail(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{
		"ok":    false,
		"error": message,
	})
}

// dbFail 处理数据库返回的错误。找不到记录是 404，其余是 500。
func dbFail(c *gin.Context, err error) {
	if errors.Is(err, store.ErrNotFound) {
		jsonFail(c, http.StatusNotFound, "这条记录不存在，可能已经删除了")
		return
	}
	log.Printf("request_id=%s path=%s err=%v", middleware.ID(c), c.Request.URL.Path, err)
	jsonFail(c, http.StatusInternalServerError, "服务器内部错误")
}
