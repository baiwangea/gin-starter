package model

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// 下面的函数解析列表和月报的查询参数，例如 ?month=2026-12&page=1。
// 规则和记一笔一样：第二个返回值是中文提示，空字符串表示参数合法。

// ListFilter 是明细列表的查询条件。零值字段表示「这个条件不限制」。
type ListFilter struct {
	Type     string
	Category string
	From     string // 含当天，YYYY-MM-DD
	To       string // 含当天，YYYY-MM-DD
	Keyword  string
	Page     int
	PageSize int
}

// Month 表示一个自然月。
// 查询用左闭右开：[Start, End)。这样不用自己算这个月有 28 天还是 31 天。
type Month struct {
	Label string // 2026-12
	Start string // 2026-12-01
	End   string // 2027-01-01，这一天本身不算进本月
}

// ParseListFilter 从 URL 查询参数里读出列表条件。
// 现在的时间不用传进来：列表没有「默认本月」这种规则，调用方想限月份就传 from/to。
func ParseListFilter(q url.Values) (ListFilter, string) {
	var f ListFilter

	typ, msg := optionalType(q.Get("type"))
	if msg != "" {
		return ListFilter{}, msg
	}
	f.Type = typ

	f.Category = strings.TrimSpace(q.Get("category"))
	if f.Category != "" && !knownCategory(f.Category) {
		return ListFilter{}, "不认识的分类"
	}
	if f.Type != "" && f.Category != "" && !categoryAllowed(f.Type, f.Category) {
		return ListFilter{}, "分类和收支类型对不上"
	}

	f.From = strings.TrimSpace(q.Get("from"))
	if f.From != "" {
		if msg := validateDate(f.From); msg != "" {
			return ListFilter{}, msg
		}
	}
	f.To = strings.TrimSpace(q.Get("to"))
	if f.To != "" {
		if msg := validateDate(f.To); msg != "" {
			return ListFilter{}, msg
		}
	}
	// YYYY-MM-DD 可以直接按字符串比大小。
	if f.From != "" && f.To != "" && f.From > f.To {
		return ListFilter{}, "开始日期不能晚于结束日期"
	}

	f.Keyword = strings.TrimSpace(q.Get("q"))
	if utf8.RuneCountInString(f.Keyword) > 50 {
		return ListFilter{}, "搜索关键字最多 50 个字"
	}

	page, msg := positiveQuery("page", q.Get("page"), 1, 1_000_000)
	if msg != "" {
		return ListFilter{}, msg
	}
	f.Page = page
	pageSize, msg := positiveQuery("page_size", q.Get("page_size"), 20, 100)
	if msg != "" {
		return ListFilter{}, msg
	}
	f.PageSize = pageSize
	return f, ""
}

// ParseMonth 解析 ?month=2026-12。month 为空时用 now 所在的月份。
// now 由调用方传入，测试就可以固定时间，不用去改电脑时钟。
func ParseMonth(raw string, now time.Time) (Month, string) {
	label := strings.TrimSpace(raw)
	if label == "" {
		label = now.Format("2006-01")
	}
	start, err := time.Parse("2006-01", label)
	if err != nil || start.Format("2006-01") != label {
		return Month{}, "month 需要是 YYYY-MM，例如 2026-12"
	}
	return Month{
		Label: label,
		Start: start.Format("2006-01-02"),
		End:   start.AddDate(0, 1, 0).Format("2006-01-02"),
	}, ""
}

func optionalType(raw string) (string, string) {
	if strings.TrimSpace(raw) == "" {
		return "", ""
	}
	return normalizeType(raw)
}

func positiveQuery(name, raw string, fallback, max int) (int, string) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fallback, ""
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return 0, name + " 必须是正整数"
	}
	if n > max {
		return 0, fmt.Sprintf("%s 不能大于 %d", name, max)
	}
	return n, ""
}
