// Package handler 把 HTTP 请求翻译成对存储层的调用。
//
// 一层只做一层的事：
//   - 这里负责状态码、JSON、路径里的 id
//   - model 负责这笔记账合不合法
//   - store 负责 SQL
package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"pocket-ledger/internal/middleware"
	"pocket-ledger/internal/model"
	"pocket-ledger/internal/response"
	"pocket-ledger/internal/store"

	"github.com/gin-gonic/gin"
)

// Store 是本层要用到的数据库能力。
// *store.SQLite 已经实现了这些方法，所以能直接传进来。
// 写成接口，是为了让路由不依赖具体的数据库类型。
type Store interface {
	Create(ctx context.Context, tx model.Transaction) (model.Transaction, error)
	Get(ctx context.Context, id int64) (model.Transaction, error)
	Update(ctx context.Context, id int64, tx model.Transaction) (model.Transaction, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, f model.ListFilter) ([]model.Transaction, int, error)
	Summarize(ctx context.Context, start, end string) (store.Summary, error)
}

// Handler 处理 /api 下的记账接口。
// 数据库调用都带上 c.Request.Context()：客户端断开后，查询会跟着取消。
type Handler struct {
	store Store
}

// New 创建接口处理器。
func New(s Store) *Handler {
	return &Handler{store: s}
}

// Health 给监控或人使用，用来确认进程还活着。
func Health(c *gin.Context) {
	response.OK(c, map[string]string{"service": "pocket-ledger"})
}

type categoriesView struct {
	Expense []string `json:"expense"`
	Income  []string `json:"income"`
}

// Categories 返回收支分类。页面的下拉框用这份数据，避免前后端各写一份。
func (h *Handler) Categories(c *gin.Context) {
	response.OK(c, categoriesView{
		Expense: model.ExpenseCategories,
		Income:  model.IncomeCategories,
	})
}

// Create 记一笔。成功时状态码是 201。
func (h *Handler) Create(c *gin.Context) {
	tx, ok := bindTransaction(c)
	if !ok {
		return
	}
	saved, err := h.store.Create(c.Request.Context(), tx)
	if err != nil {
		h.fail(c, err)
		return
	}
	response.Created(c, model.View(saved))
}

// Get 读取一笔。
func (h *Handler) Get(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		h.fail(c, err)
		return
	}
	tx, err := h.store.Get(c.Request.Context(), id)
	if err != nil {
		h.fail(c, err)
		return
	}
	response.OK(c, model.View(tx))
}

// Update 整笔覆盖。没传的字段会按「空」校验，所以修改时要带上全部字段。
func (h *Handler) Update(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		h.fail(c, err)
		return
	}
	tx, ok := bindTransaction(c)
	if !ok {
		return
	}
	saved, err := h.store.Update(c.Request.Context(), id, tx)
	if err != nil {
		h.fail(c, err)
		return
	}
	response.OK(c, model.View(saved))
}

type deletedView struct {
	Deleted bool  `json:"deleted"`
	ID      int64 `json:"id"`
}

// Delete 删除一笔。
func (h *Handler) Delete(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		h.fail(c, err)
		return
	}
	if err := h.store.Delete(c.Request.Context(), id); err != nil {
		h.fail(c, err)
		return
	}
	response.OK(c, deletedView{Deleted: true, ID: id})
}

type listView struct {
	Items    []model.TransactionView `json:"items"`
	Total    int                     `json:"total"`
	Page     int                     `json:"page"`
	PageSize int                     `json:"page_size"`
}

// List 按类型、分类、日期和备注关键字筛选，并分页。
func (h *Handler) List(c *gin.Context) {
	filter, err := model.ParseListFilter(c.Request.URL.Query())
	if err != nil {
		h.fail(c, err)
		return
	}
	items, total, err := h.store.List(c.Request.Context(), filter)
	if err != nil {
		h.fail(c, err)
		return
	}
	views := make([]model.TransactionView, 0, len(items))
	for _, item := range items {
		views = append(views, model.View(item))
	}
	response.OK(c, listView{
		Items:    views,
		Total:    total,
		Page:     filter.Page,
		PageSize: filter.PageSize,
	})
}

type summaryView struct {
	Month        string         `json:"month"`
	IncomeCents  int64          `json:"income_cents"`
	ExpenseCents int64          `json:"expense_cents"`
	BalanceCents int64          `json:"balance_cents"`
	IncomeYuan   string         `json:"income_yuan"`
	ExpenseYuan  string         `json:"expense_yuan"`
	BalanceYuan  string         `json:"balance_yuan"`
	Count        int            `json:"count"`
	ByCategory   []categoryView `json:"by_category"`
}

type categoryView struct {
	Type       string `json:"type"`
	TypeLabel  string `json:"type_label"`
	Category   string `json:"category"`
	TotalCents int64  `json:"total_cents"`
	TotalYuan  string `json:"total_yuan"`
	Count      int    `json:"count"`
}

// Summary 返回某个月的收入、支出、结余，以及每个分类的合计。
// month 缺省时用服务器当前月份。
func (h *Handler) Summary(c *gin.Context) {
	month, err := model.ParseMonth(c.Query("month"), time.Now())
	if err != nil {
		h.fail(c, err)
		return
	}
	sum, err := h.store.Summarize(c.Request.Context(), month.Start, month.End)
	if err != nil {
		h.fail(c, err)
		return
	}
	categories := make([]categoryView, 0, len(sum.Categories))
	count := 0
	for _, row := range sum.Categories {
		label := "支出"
		if row.Type == model.TypeIncome {
			label = "收入"
		}
		categories = append(categories, categoryView{
			Type:       row.Type,
			TypeLabel:  label,
			Category:   row.Category,
			TotalCents: row.TotalCents,
			TotalYuan:  model.FormatYuan(row.TotalCents),
			Count:      row.Count,
		})
		count += row.Count
	}
	balance := sum.IncomeCents - sum.ExpenseCents
	response.OK(c, summaryView{
		Month:        month.Label,
		IncomeCents:  sum.IncomeCents,
		ExpenseCents: sum.ExpenseCents,
		BalanceCents: balance,
		IncomeYuan:   model.FormatYuan(sum.IncomeCents),
		ExpenseYuan:  model.FormatYuan(sum.ExpenseCents),
		BalanceYuan:  model.FormatYuan(balance),
		Count:        count,
		ByCategory:   categories,
	})
}

// bindTransaction 读取 JSON 并校验。失败时已经写好响应，返回 ok=false。
func bindTransaction(c *gin.Context) (model.Transaction, bool) {
	var in model.TransactionInput
	if err := c.ShouldBindJSON(&in); err != nil {
		// 不把 Gin 的英文错误原样抛给页面。最常见的情况是 JSON 坏了，或金额被传成了数字。
		response.Error(c, http.StatusBadRequest, `请求格式不正确。amount_yuan 请传字符串，例如 "12.50"`)
		return model.Transaction{}, false
	}
	tx, err := model.Normalize(in)
	if err != nil {
		writeErr(c, err)
		return model.Transaction{}, false
	}
	return tx, true
}

func parseID(c *gin.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, model.Invalid("id 必须是正整数")
	}
	return id, nil
}

func (h *Handler) fail(c *gin.Context, err error) {
	writeErr(c, err)
}

func writeErr(c *gin.Context, err error) {
	var invalid *model.ValidationError
	if errors.As(err, &invalid) {
		response.Error(c, http.StatusBadRequest, invalid.Error())
		return
	}
	if errors.Is(err, store.ErrNotFound) {
		response.Error(c, http.StatusNotFound, "这条记录不存在，可能已经删除了")
		return
	}
	// 未知错误只把细节写进服务器日志。响应里不带 SQL 或路径，避免泄露内部实现。
	log.Printf("request_id=%s path=%s err=%v", middleware.ID(c), c.Request.URL.Path, err)
	response.Error(c, http.StatusInternalServerError, "服务器内部错误")
}
