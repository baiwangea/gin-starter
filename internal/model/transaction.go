// Package model 检查用户输入，并规定账本在程序里长什么样。
// 它不碰 HTTP，也不写 SQL。handler 先调用这里，通过了再交给 store。
//
// 校验函数统一返回 (结果, 中文提示)。提示是空字符串 "" 才算通过。
// 这样新手不用先学自定义错误类型，看 if msg != "" 就知道该不该返回 400。
package model

import (
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// TypeExpense 和 TypeIncome 是写进数据库的值。
	// 接口也接受中文「支出」「收入」，进入数据库前会先归一成这两个单词。
	TypeExpense = "expense"
	TypeIncome  = "income"
)

// ExpenseCategories 是支出分类。用切片是为了顺序稳定：
// map 的遍历顺序是随机的，下拉框会每次刷新都不一样。
var ExpenseCategories = []string{
	"餐饮", "交通", "购物", "住房", "娱乐", "医疗", "教育", "其他支出", "通讯",
}

// IncomeCategories 是收入分类。
var IncomeCategories = []string{
	"工资", "奖金", "理财", "其他收入",
}

// Transaction 是一条已经校验过的账。金额单位是分。
// OccurredOn 只有年月日。它是「记账日期」，不是「写入数据库的那一瞬间」，
// 所以用字符串而不是 time.Time。格式固定为 YYYY-MM-DD，
// 这种格式按普通字符串排序，结果和按时间排序是一样的。
type Transaction struct {
	ID          int64
	Type        string
	AmountCents int64
	Category    string
	Note        string
	OccurredOn  string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// TransactionInput 是浏览器或 curl 送来的原始 JSON，还没检查过。
// 反引号里的 json:"type" 是结构体标签：JSON 字段叫 type，就填进这个 Go 字段。
// 金额用字符串，避开 JSON 数字的浮点误差。0.1 在计算机里常常不是精确的 0.1。
type TransactionInput struct {
	Type       string `json:"type"`
	AmountYuan string `json:"amount_yuan"`
	Category   string `json:"category"`
	Note       string `json:"note"`
	OccurredOn string `json:"occurred_on"`
}

// TransactionView 是返回给前端的形状。同时给「分」和「元」：
// 计算用分，显示用元，页面就不用自己做除法。
type TransactionView struct {
	ID          int64     `json:"id"`
	Type        string    `json:"type"`
	TypeLabel   string    `json:"type_label"`
	AmountCents int64     `json:"amount_cents"`
	AmountYuan  string    `json:"amount_yuan"`
	Category    string    `json:"category"`
	Note        string    `json:"note"`
	OccurredOn  string    `json:"occurred_on"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// View 把领域对象转成接口响应。
func View(t Transaction) TransactionView {
	label := "支出"
	if t.Type == TypeIncome {
		label = "收入"
	}
	return TransactionView{
		ID:          t.ID,
		Type:        t.Type,
		TypeLabel:   label,
		AmountCents: t.AmountCents,
		AmountYuan:  FormatYuan(t.AmountCents),
		Category:    t.Category,
		Note:        t.Note,
		OccurredOn:  t.OccurredOn,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}
}

// Normalize 检查并整理一笔记账。
// 第二个返回值是给用户看的中文。空字符串表示通过，这时才能写入数据库。
func Normalize(in TransactionInput) (Transaction, string) {
	typ, msg := normalizeType(in.Type)
	if msg != "" {
		return Transaction{}, msg
	}

	cents, msg := YuanToCents(in.AmountYuan)
	if msg != "" {
		return Transaction{}, msg
	}

	category := strings.TrimSpace(in.Category)
	if category == "" {
		return Transaction{}, "请选择分类"
	}
	if !categoryAllowed(typ, category) {
		return Transaction{}, "分类和收支类型对不上"
	}

	note := strings.TrimSpace(in.Note)
	// 用字数而不是字节数。中文一个字占 3 个字节，按字节限制会让备注短得莫名其妙。
	if utf8.RuneCountInString(note) > 200 {
		return Transaction{}, "备注最多 200 个字"
	}

	occurredOn := strings.TrimSpace(in.OccurredOn)
	if msg := validateDate(occurredOn); msg != "" {
		return Transaction{}, msg
	}

	return Transaction{
		Type:        typ,
		AmountCents: cents,
		Category:    category,
		Note:        note,
		OccurredOn:  occurredOn,
	}, ""
}

func normalizeType(raw string) (string, string) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "":
		return "", "请选择收入或支出"
	case TypeExpense, "支出":
		return TypeExpense, ""
	case TypeIncome, "收入":
		return TypeIncome, ""
	default:
		return "", "类型只能是支出或收入"
	}
}

func categoryAllowed(typ, category string) bool {
	list := ExpenseCategories
	if typ == TypeIncome {
		list = IncomeCategories
	}
	for _, name := range list {
		if name == category {
			return true
		}
	}
	return false
}

func knownCategory(category string) bool {
	return categoryAllowed(TypeExpense, category) || categoryAllowed(TypeIncome, category)
}

func validateDate(s string) string {
	if s == "" {
		return "请选择日期"
	}
	// time.Parse 遇到 2026-02-31 会悄悄进位成 3 月，所以要再格式化回去比对。
	parsed, err := time.Parse("2006-01-02", s)
	if err != nil || parsed.Format("2006-01-02") != s {
		return "日期需要是 YYYY-MM-DD，例如 2026-12-13"
	}
	return ""
}
