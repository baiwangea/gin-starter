package model

import (
	"net/url"
	"testing"
	"time"
)

func TestYuanToCents(t *testing.T) {
	// 表驱动测试：输入和期望排成一张表。以后加例子，只加一行。
	tests := []struct {
		in   string
		want int64
		ok   bool
	}{
		{in: "12.50", want: 1250, ok: true},
		{in: "12.5", want: 1250, ok: true},
		{in: "12", want: 1200, ok: true},
		{in: ".5", want: 50, ok: true},
		{in: "0.01", want: 1, ok: true},
		{in: " 18.50 ", want: 1850, ok: true},
		{in: "0", ok: false},
		{in: "-1", ok: false},
		{in: "12.345", ok: false},
		{in: "1,000", ok: false},
		{in: "", ok: false},
		{in: "abc", ok: false},
		{in: "¥12", ok: false},
	}
	for _, tt := range tests {
		got, err := YuanToCents(tt.in)
		if tt.ok {
			if err != nil || got != tt.want {
				t.Fatalf("YuanToCents(%q)=%d,%v，期望 %d", tt.in, got, err, tt.want)
			}
			continue
		}
		if err == nil {
			t.Fatalf("YuanToCents(%q) 应该失败，实际得到 %d", tt.in, got)
		}
	}
}

func TestFormatYuan(t *testing.T) {
	if got := FormatYuan(1250); got != "12.50" {
		t.Fatalf("FormatYuan(1250)=%s", got)
	}
	if got := FormatYuan(50); got != "0.50" {
		t.Fatalf("FormatYuan(50)=%s", got)
	}
	if got := FormatYuan(-650); got != "-6.50" {
		t.Fatalf("FormatYuan(-650)=%s", got)
	}
}

func TestNormalize(t *testing.T) {
	tx, err := Normalize(TransactionInput{
		Type:       "支出",
		AmountYuan: "18.50",
		Category:   "餐饮",
		Note:       " 午餐 ",
		OccurredOn: "2026-12-13",
	})
	if err != nil {
		t.Fatal(err)
	}
	if tx.Type != TypeExpense || tx.AmountCents != 1850 || tx.Note != "午餐" {
		t.Fatalf("整理结果不对：%+v", tx)
	}

	_, err = Normalize(TransactionInput{
		Type:       "income",
		AmountYuan: "10",
		Category:   "餐饮",
		OccurredOn: "2026-12-13",
	})
	if err == nil {
		t.Fatal("收入不该能使用餐饮分类")
	}

	_, err = Normalize(TransactionInput{
		Type:       "expense",
		AmountYuan: "10",
		Category:   "餐饮",
		OccurredOn: "2026-02-31",
	})
	if err == nil {
		t.Fatal("不存在的日期应该被拒绝")
	}
}

func TestParseMonth(t *testing.T) {
	now := time.Date(2026, 5, 2, 0, 0, 0, 0, time.Local)
	got, err := ParseMonth("", now)
	if err != nil {
		t.Fatal(err)
	}
	if got.Label != "2026-05" || got.Start != "2026-05-01" || got.End != "2026-06-01" {
		t.Fatalf("默认月份不对：%+v", got)
	}

	got, err = ParseMonth("2026-12", now)
	if err != nil {
		t.Fatal(err)
	}
	if got.Start != "2026-12-01" || got.End != "2027-01-01" {
		t.Fatalf("12 月的右边界应该落到次年 1 月：%+v", got)
	}

	if _, err := ParseMonth("2026-13", now); err == nil {
		t.Fatal("13 月应该失败")
	}
}

func TestParseListFilter(t *testing.T) {
	q := url.Values{}
	q.Set("type", "收入")
	q.Set("category", "工资")
	q.Set("from", "2026-12-01")
	q.Set("to", "2026-12-31")
	q.Set("q", "工资")
	got, err := ParseListFilter(q)
	if err != nil {
		t.Fatal(err)
	}
	if got.Type != TypeIncome || got.Category != "工资" || got.Page != 1 || got.PageSize != 20 {
		t.Fatalf("解析结果不对：%+v", got)
	}

	q.Set("to", "2026-11-01")
	if _, err := ParseListFilter(q); err == nil {
		t.Fatal("开始日期晚于结束日期时应该失败")
	}

	q.Set("to", "2026-12-31")
	q.Set("page_size", "1000")
	if _, err := ParseListFilter(q); err == nil {
		t.Fatal("page_size 超过 100 应该失败")
	}
}
