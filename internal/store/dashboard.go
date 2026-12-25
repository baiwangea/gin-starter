package store

import (
	"context"
	"fmt"
)

// DailySum 是某一天的收支合计，给汇总页的趋势图和 KPI 迷你线用。
type DailySum struct {
	Date         string
	IncomeCents  int64
	ExpenseCents int64
	Count        int
}

// DailySums 统计 [start, end) 每天的收支。
// 没有账的日期不会出现在结果里，调用方负责把缺口补成 0，
// 这样趋势图每天都有一个点，不会断线。
func (s *SQLite) DailySums(ctx context.Context, start, end string) ([]DailySum, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT occurred_on,
			SUM(CASE type WHEN 'income' THEN amount_cents ELSE 0 END) AS income_cents,
			SUM(CASE type WHEN 'expense' THEN amount_cents ELSE 0 END) AS expense_cents,
			COUNT(*) AS cnt
		FROM transactions
		WHERE occurred_on >= ? AND occurred_on < ?
		GROUP BY occurred_on
		ORDER BY occurred_on`, start, end)
	if err != nil {
		return nil, fmt.Errorf("daily sums: %w", err)
	}
	defer rows.Close()

	days := make([]DailySum, 0)
	for rows.Next() {
		var day DailySum
		if err := rows.Scan(&day.Date, &day.IncomeCents, &day.ExpenseCents, &day.Count); err != nil {
			return nil, fmt.Errorf("scan daily sum: %w", err)
		}
		days = append(days, day)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("daily sums: %w", err)
	}
	return days, nil
}
