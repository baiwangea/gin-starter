// Package store 负责把账写进 SQLite 文件，再读出来。
//
// 这里不再检查「金额合不合法」。调用方要先用 model.Normalize，通过了才进来。
//
// SQL 里的问号是占位符。用户输入通过后面的参数传进去，不要用 + 拼进 SQL 句子。
// 拼进去的话，备注里如果有人写了 SQL，就可能改掉你的数据库，这叫 SQL 注入。
//
// database/sql 是 Go 自带的数据库接口。真正认识 SQLite 文件格式的是下面导入的驱动。
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"pocket-ledger/internal/model"

	// 下划线导入不会在代码里直接使用这个包，但会执行它的 init，
	// 从而把驱动注册到 database/sql。漏掉这一行时，sql.Open 会报 unknown driver。
	//
	// 驱动名是 "sqlite"，不是网上很多例子里的 "sqlite3"。
	// "sqlite3" 属于 github.com/mattn/go-sqlite3，那个库需要本机有 C 编译器。
	// modernc.org/sqlite 是纯 Go 实现，Windows 和 Mac 都可以直接 go run。
	_ "modernc.org/sqlite"
)

// ErrNotFound 表示按 id 没有找到账。HTTP 层把它变成 404。
var ErrNotFound = errors.New("transaction not found")

// SQLite 是账本的存储。同一个文件上限制成一个连接，避免新手遇到 database is locked。
type SQLite struct {
	db *sql.DB
}

// Open 打开（没有则创建）数据库文件，并建好表。
func Open(path string) (*SQLite, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create db directory: %w", err)
	}

	// file: 开头是这个驱动要求的写法。Windows 路径里的 \ 要换成 /。
	dsn := "file:" + filepath.ToSlash(path)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	// SQLite 同一时刻只适合一个写连接。连接池开大了，并发写入会互相锁住。
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	s := &SQLite{db: db}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := s.db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}
	if err := s.migrate(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

// Close 关闭数据库连接。进程退出前调用。
func (s *SQLite) Close() error {
	return s.db.Close()
}

func (s *SQLite) migrate(ctx context.Context) error {
	// 每条语句单独执行。database/sql 不保证一次 Exec 能跑多条 SQL。
	statements := []string{
		`CREATE TABLE IF NOT EXISTS transactions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			type TEXT NOT NULL CHECK (type IN ('income', 'expense')),
			amount_cents INTEGER NOT NULL CHECK (amount_cents > 0),
			category TEXT NOT NULL,
			note TEXT NOT NULL DEFAULT '',
			occurred_on TEXT NOT NULL,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		// 列表和月汇总都按日期筛，索引让数据变多以后仍然快。
		`CREATE INDEX IF NOT EXISTS idx_transactions_occurred_on ON transactions (occurred_on)`,
		// 等写锁最多 5 秒，而不是立刻失败。
		`PRAGMA busy_timeout = 5000`,
	}
	for _, stmt := range statements {
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("migrate: %w", err)
		}
	}
	return nil
}

// txColumns 的顺序必须和 scanTx 里 Scan 的顺序一致。
const txColumns = "id, type, amount_cents, category, note, occurred_on, created_at, updated_at"

type scanner interface {
	Scan(dest ...any) error
}

// scanTx 把查询出来的一行填进 Transaction。
// Scan 的参数必须是地址（前面带 &），数据库才能把值写进这些变量。
// 列的顺序必须和上面 txColumns 里写的顺序一样，对错一位，后面的字段就会串掉。
func scanTx(row scanner) (model.Transaction, error) {
	var (
		t                  model.Transaction
		createdAt, updated string
	)
	err := row.Scan(
		&t.ID,
		&t.Type,
		&t.AmountCents,
		&t.Category,
		&t.Note,
		&t.OccurredOn,
		&createdAt,
		&updated,
	)
	if err != nil {
		return model.Transaction{}, err
	}
	t.CreatedAt, err = time.Parse(time.RFC3339, createdAt)
	if err != nil {
		return model.Transaction{}, fmt.Errorf("parse created_at: %w", err)
	}
	t.UpdatedAt, err = time.Parse(time.RFC3339, updated)
	if err != nil {
		return model.Transaction{}, fmt.Errorf("parse updated_at: %w", err)
	}
	return t, nil
}

// Create 插入一笔记账，并返回带 id 和时间的完整记录。
//
// 问号按顺序对应下面的参数：第一个 ? 是 tx.Type，第二个是金额，依此类推。
// RETURNING 让插入完成后立刻把新的一行查出来，这样就有数据库分配的 id。
// QueryRowContext 只期望一行。ctx 取消时，这个查询也会停。
func (s *SQLite) Create(ctx context.Context, tx model.Transaction) (model.Transaction, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	row := s.db.QueryRowContext(ctx, `
		INSERT INTO transactions (type, amount_cents, category, note, occurred_on, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		RETURNING `+txColumns,
		tx.Type, tx.AmountCents, tx.Category, tx.Note, tx.OccurredOn, now, now,
	)
	saved, err := scanTx(row)
	if err != nil {
		return model.Transaction{}, fmt.Errorf("insert transaction: %w", err)
	}
	return saved, nil
}

// Get 按 id 读取。sql.ErrNoRows 表示一行都没有，这里换成 ErrNotFound，方便接口返回 404。
func (s *SQLite) Get(ctx context.Context, id int64) (model.Transaction, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+txColumns+` FROM transactions WHERE id = ?`, id)
	tx, err := scanTx(row)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Transaction{}, ErrNotFound
	}
	if err != nil {
		return model.Transaction{}, fmt.Errorf("get transaction: %w", err)
	}
	return tx, nil
}

// Update 覆盖一笔记账的业务字段。created_at 保持不变。
func (s *SQLite) Update(ctx context.Context, id int64, tx model.Transaction) (model.Transaction, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	row := s.db.QueryRowContext(ctx, `
		UPDATE transactions
		SET type = ?, amount_cents = ?, category = ?, note = ?, occurred_on = ?, updated_at = ?
		WHERE id = ?
		RETURNING `+txColumns,
		tx.Type, tx.AmountCents, tx.Category, tx.Note, tx.OccurredOn, now, id,
	)
	saved, err := scanTx(row)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Transaction{}, ErrNotFound
	}
	if err != nil {
		return model.Transaction{}, fmt.Errorf("update transaction: %w", err)
	}
	return saved, nil
}

// Delete 删除一笔。本来就没有这条时返回 ErrNotFound，方便接口区分「删掉了」和「id 写错了」。
func (s *SQLite) Delete(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM transactions WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete transaction: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete transaction rows: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// List 按条件分页查询。返回的切片在没有数据时是空数组，不是 nil，
// 这样 JSON 会是 [] 而不是 null，前端可以直接 for 循环。
func (s *SQLite) List(ctx context.Context, f model.ListFilter) ([]model.Transaction, int, error) {
	whereSQL, args := buildWhere(f)

	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions `+whereSQL, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count transactions: %w", err)
	}

	// 重新做一个切片再追加 LIMIT。如果直接 append 到 args，
	// 有可能改到上面 COUNT 还在用的那块底层数组。
	limitArgs := make([]any, 0, len(args)+2)
	limitArgs = append(limitArgs, args...)
	offset := (f.Page - 1) * f.PageSize
	limitArgs = append(limitArgs, f.PageSize, offset)

	rows, err := s.db.QueryContext(ctx, `
		SELECT `+txColumns+` FROM transactions `+whereSQL+`
		ORDER BY occurred_on DESC, id DESC
		LIMIT ? OFFSET ?`, limitArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list transactions: %w", err)
	}
	defer rows.Close()

	items := make([]model.Transaction, 0)
	for rows.Next() {
		tx, err := scanTx(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan transaction: %w", err)
		}
		items = append(items, tx)
	}
	// 循环中途出错不会立刻返回，必须在结束后看 rows.Err()。
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list transactions: %w", err)
	}
	return items, total, nil
}

func buildWhere(f model.ListFilter) (string, []any) {
	clauses := make([]string, 0, 5)
	args := make([]any, 0, 5)
	if f.Type != "" {
		clauses = append(clauses, "type = ?")
		args = append(args, f.Type)
	}
	if f.Category != "" {
		clauses = append(clauses, "category = ?")
		args = append(args, f.Category)
	}
	if f.From != "" {
		clauses = append(clauses, "occurred_on >= ?")
		args = append(args, f.From)
	}
	if f.To != "" {
		clauses = append(clauses, "occurred_on <= ?")
		args = append(args, f.To)
	}
	if f.Keyword != "" {
		// ESCAPE 让用户搜「100%」时，% 只是普通字符，不是通配符。
		clauses = append(clauses, `note LIKE ? ESCAPE '\'`)
		args = append(args, likePattern(f.Keyword))
	}
	if len(clauses) == 0 {
		return "", args
	}
	return "WHERE " + strings.Join(clauses, " AND "), args
}

func likePattern(keyword string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return "%" + replacer.Replace(keyword) + "%"
}

// CategorySum 是一个月里某个分类的合计。
type CategorySum struct {
	Type       string
	Category   string
	TotalCents int64
	Count      int
}

// Summary 是一个月的收支合计。
type Summary struct {
	IncomeCents  int64
	ExpenseCents int64
	Categories   []CategorySum
}

// Summarize 统计 [start, end) 这段日期。分类加总就是月合计，所以只查一次。
func (s *SQLite) Summarize(ctx context.Context, start, end string) (Summary, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT type, category, SUM(amount_cents) AS total_cents, COUNT(*) AS cnt
		FROM transactions
		WHERE occurred_on >= ? AND occurred_on < ?
		GROUP BY type, category
		ORDER BY CASE type WHEN 'expense' THEN 0 ELSE 1 END, total_cents DESC`,
		start, end,
	)
	if err != nil {
		return Summary{}, fmt.Errorf("summarize: %w", err)
	}
	defer rows.Close()

	sum := Summary{Categories: make([]CategorySum, 0)}
	for rows.Next() {
		var row CategorySum
		if err := rows.Scan(&row.Type, &row.Category, &row.TotalCents, &row.Count); err != nil {
			return Summary{}, fmt.Errorf("scan summary: %w", err)
		}
		switch row.Type {
		case model.TypeIncome:
			sum.IncomeCents += row.TotalCents
		case model.TypeExpense:
			sum.ExpenseCents += row.TotalCents
		}
		sum.Categories = append(sum.Categories, row)
	}
	if err := rows.Err(); err != nil {
		return Summary{}, fmt.Errorf("summarize: %w", err)
	}
	return sum, nil
}

// SeedIfEmpty 在一张空表里放几笔示例数据，方便第一次打开页面就能看到效果。
// 返回 true 表示这次确实写入了。已经有数据则什么都不做。
//
// 这是单机小工具：两个进程抢着第一次启动时，有可能各写一份示例数据。这里不加分布式锁。
func (s *SQLite) SeedIfEmpty(ctx context.Context) (bool, error) {
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions`).Scan(&n); err != nil {
		return false, fmt.Errorf("count before seed: %w", err)
	}
	if n > 0 {
		return false, nil
	}

	now := time.Now()
	today := now.Format("2006-01-02")
	yesterday := now.AddDate(0, 0, -1).Format("2006-01-02")
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02")
	lastMonth := now.AddDate(0, -1, 0).Format("2006-01-02")

	// 金额写成「分」，旁边注明对应的元，读代码时不用心算。
	samples := []model.Transaction{
		{Type: model.TypeIncome, AmountCents: 850000, Category: "工资", Note: "本月工资", OccurredOn: monthStart}, // 8500.00 元
		{Type: model.TypeExpense, AmountCents: 150000, Category: "住房", Note: "房租", OccurredOn: monthStart},  // 1500.00 元
		{Type: model.TypeExpense, AmountCents: 8990, Category: "购物", Note: "日用品", OccurredOn: monthStart},   // 89.90 元
		{Type: model.TypeExpense, AmountCents: 1850, Category: "餐饮", Note: "午餐 沙县", OccurredOn: today},      // 18.50 元
		{Type: model.TypeExpense, AmountCents: 400, Category: "交通", Note: "地铁", OccurredOn: today},          // 4.00 元
		{Type: model.TypeExpense, AmountCents: 3600, Category: "餐饮", Note: "晚饭", OccurredOn: yesterday},     // 36.00 元
		{Type: model.TypeIncome, AmountCents: 6600, Category: "理财", Note: "余额宝收益", OccurredOn: lastMonth},   // 66.00 元
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("begin seed: %w", err)
	}
	// 出错就回滚。Commit 成功后再把 rollback 变成空操作。
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	stamp := time.Now().UTC().Format(time.RFC3339)
	for _, item := range samples {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO transactions (type, amount_cents, category, note, occurred_on, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)`,
			item.Type, item.AmountCents, item.Category, item.Note, item.OccurredOn, stamp, stamp,
		)
		if err != nil {
			return false, fmt.Errorf("seed insert: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("commit seed: %w", err)
	}
	committed = true
	return true, nil
}
