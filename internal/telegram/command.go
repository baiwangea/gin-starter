package telegram

import (
	"context"
	"fmt"
	"html"
	"log"
	"strconv"
	"strings"
	"time"

	"pocket-ledger/internal/model"
	"pocket-ledger/internal/store"
)

// 回复用 Telegram HTML。用户写的分类和备注必须先 html.EscapeString，
// 否则备注里一个 < 会让整条消息发送失败。表情和标签是写死的，不来自用户输入。
//
// <blockquote> 会被 Telegram 画成左边带色条的卡片。
// 金额、分类、日期各占一行，比只加粗一整段更容易扫读。

const helpText = `📒 <b>口袋记账</b>
聊天里记下的账和网页是同一本，刷新页面就能看到。

<b>✨ 记一笔</b>
<blockquote>日期默认今天，备注可以不写

<code>/add 支出 18.50 餐饮 午餐</code>

也可以不打命令，直接发：
<code>支出 18.50 餐饮 午餐</code></blockquote>

<b>📌 菜单</b>
<blockquote>📋 /list　本月最近 5 笔
📊 /summary　本月收入、支出、结余
🏷 /categories　全部分类
🪪 /whoami　我的 chat id
❓ /help　回到这里</blockquote>`

// Reply 根据一条聊天文字决定回复什么。
// allowedChatID 为 0 时不限制是谁在说话。
func Reply(ctx context.Context, db *store.SQLite, allowedChatID, chatID int64, text string) string {
	cmd, args := splitCommand(text)
	if cmd == "whoami" {
		return fmt.Sprintf("🪪 <b>你的 chat id</b>\n把下面这串数字填进 .env 的 TELEGRAM_CHAT_ID，重启服务后，只有这个聊天能记账。\n\n<blockquote><code>%d</code></blockquote>", chatID)
	}
	if allowedChatID != 0 && chatID != allowedChatID {
		return fmt.Sprintf("🔒 <b>无法记账</b>\n这个机器人只接受指定聊天。\n\n<blockquote>你的 chat id\n<code>%d</code></blockquote>\n把这个数字交给管理员，填进 TELEGRAM_CHAT_ID。", chatID)
	}
	switch cmd {
	case "start", "help":
		return helpText
	case "categories":
		return "🏷 <b>可用分类</b>\n记账时，分类必须是下面其中一项。\n\n<b>📤 支出</b>\n<blockquote>" + joinCategories(model.ExpenseCategories) +
			"</blockquote>\n<b>📥 收入</b>\n<blockquote>" + joinCategories(model.IncomeCategories) + "</blockquote>"
	case "记", "add", "记一笔":
		return add(ctx, db, args)
	case "list", "明细":
		return list(ctx, db)
	case "summary", "月报", "汇总":
		return summary(ctx, db)
	default:
		return "🤔 <b>没看懂这句话</b>\n<blockquote>可以这样记账：\n<code>支出 18.50 餐饮 午餐</code>\n\n或点输入框左边的 / 菜单。</blockquote>"
	}
}

// splitCommand 把消息拆成命令和后面的参数。
// 「/记@mybot 支出 1 餐饮」里，@机器人名会被去掉，命令仍是「记」。
// 不以 / 开头、但以「支出」或「收入」开头的句子，当成记账。
func splitCommand(text string) (cmd, args string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "help", ""
	}
	if !strings.HasPrefix(text, "/") {
		first, _, _ := strings.Cut(text, " ")
		if first == "支出" || first == "收入" {
			return "记", text
		}
		return "unknown", text
	}
	head, rest, _ := strings.Cut(text, " ")
	cmd = strings.TrimPrefix(head, "/")
	if name, _, found := strings.Cut(cmd, "@"); found {
		cmd = name
	}
	return cmd, strings.TrimSpace(rest)
}

func add(ctx context.Context, db *store.SQLite, args string) string {
	fields := strings.Fields(args)
	if len(fields) < 3 {
		return "⚠️ <b>还不能记账</b>\n类型、金额、分类要写全，备注可以不写。\n\n<blockquote>示例\n<code>/add 支出 18.50 餐饮 午餐</code></blockquote>"
	}
	note := ""
	if len(fields) > 3 {
		note = strings.Join(fields[3:], " ")
	}
	tx, msg := model.Normalize(model.TransactionInput{
		Type:       fields[0],
		AmountYuan: fields[1],
		Category:   fields[2],
		Note:       note,
		OccurredOn: time.Now().Format("2006-01-02"),
	})
	if msg != "" {
		return "⚠️ <b>还不能记账</b>\n<blockquote>" + html.EscapeString(msg) + "</blockquote>\n<blockquote>示例\n<code>/add 支出 18.50 餐饮 午餐</code></blockquote>"
	}
	saved, err := db.Create(ctx, tx)
	if err != nil {
		log.Printf("telegram 记账失败：%v", err)
		return "❌ <b>记账没有成功</b>\n<blockquote>这笔没有写入账本。请稍后再试。若一直失败，查看运行服务的终端日志。</blockquote>"
	}
	view := model.View(saved)
	noteLine := "未填写"
	if view.Note != "" {
		noteLine = html.EscapeString(view.Note)
	}
	return fmt.Sprintf("✅ <b>已记下</b>\n<blockquote>%s <b>%s</b>\n🏷 分类　%s %s\n💰 金额　<b>%s%s 元</b>\n📅 日期　%s\n📝 备注　%s\n🔖 编号　#%d</blockquote>\n网页账本已同步。\n/list 最近明细　·　/summary 本月月报",
		typeEmoji(view.Type),
		view.TypeLabel,
		categoryEmoji(view.Category), html.EscapeString(view.Category),
		signOf(view.Type), html.EscapeString(groupedYuan(view.AmountYuan)),
		html.EscapeString(prettyDate(view.OccurredOn)),
		noteLine,
		view.ID,
	)
}

func list(ctx context.Context, db *store.SQLite) string {
	from, to := thisMonthRange(time.Now())
	items, total, err := db.List(ctx, model.ListFilter{
		From:     from,
		To:       to,
		Page:     1,
		PageSize: 5,
	})
	if err != nil {
		log.Printf("telegram 查询明细失败：%v", err)
		return "❌ <b>暂时查不到明细</b>\n<blockquote>请稍后再试。若一直失败，查看运行服务的终端日志。</blockquote>"
	}
	title := monthTitle(time.Now())
	if total == 0 {
		return "📋 <b>" + title + " · 明细</b>\n<blockquote>这个月还没有账。</blockquote>\n<blockquote>示例\n<code>/add 支出 18.50 餐饮 午餐</code></blockquote>"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "📋 <b>%s · 明细</b>\n最近 %d 笔，本月共 %d 笔", title, len(items), total)
	for _, item := range items {
		view := model.View(item)
		note := "未填写"
		if view.Note != "" {
			note = html.EscapeString(view.Note)
		}
		fmt.Fprintf(&b, "\n<blockquote><b>%s · %s</b>\n%s %s\n💰 <b>%s%s 元</b>\n📝 %s</blockquote>",
			html.EscapeString(shortDate(view.OccurredOn)),
			view.TypeLabel,
			categoryEmoji(view.Category),
			html.EscapeString(view.Category),
			signOf(view.Type),
			html.EscapeString(groupedYuan(view.AmountYuan)),
			note,
		)
	}
	b.WriteString("\n/summary 查看本月汇总")
	return b.String()
}

func summary(ctx context.Context, db *store.SQLite) string {
	month, msg := model.ParseMonth("", time.Now())
	if msg != "" {
		return msg
	}
	sum, err := db.Summarize(ctx, month.Start, month.End)
	if err != nil {
		log.Printf("telegram 汇总失败：%v", err)
		return "❌ <b>暂时出不了月报</b>\n<blockquote>请稍后再试。若一直失败，查看运行服务的终端日志。</blockquote>"
	}
	balance := sum.IncomeCents - sum.ExpenseCents
	var b strings.Builder
	fmt.Fprintf(&b, "📊 <b>%s · 月报</b>\n<blockquote>💚 收入　<b>%s 元</b>\n❤️ 支出　<b>%s 元</b>\n%s 结余　<b>%s 元</b></blockquote>",
		html.EscapeString(monthTitleFromLabel(month.Label)),
		html.EscapeString(groupedYuan(model.FormatYuan(sum.IncomeCents))),
		html.EscapeString(groupedYuan(model.FormatYuan(sum.ExpenseCents))),
		balanceEmoji(balance),
		html.EscapeString(signedYuan(balance)),
	)
	writeCategoryGroup(&b, "📤 支出构成", sum.Categories, model.TypeExpense)
	writeCategoryGroup(&b, "📥 收入构成", sum.Categories, model.TypeIncome)
	if len(sum.Categories) == 0 {
		b.WriteString("\n<blockquote>这个月还没有账。</blockquote>\n<blockquote>示例\n<code>/add 支出 18.50 餐饮 午餐</code></blockquote>")
	} else {
		b.WriteString("\n/list 查看最近明细")
	}
	return b.String()
}

func writeCategoryGroup(b *strings.Builder, title string, rows []store.CategorySum, typ string) {
	var matched []store.CategorySum
	var total int64
	for _, row := range rows {
		if row.Type == typ {
			matched = append(matched, row)
			total += row.TotalCents
		}
	}
	if len(matched) == 0 {
		return
	}
	fmt.Fprintf(b, "\n<b>%s</b>", title)
	for _, row := range matched {
		fmt.Fprintf(b, "\n<blockquote>%s <b>%s</b>\n%s 元 · %d 笔 · %s\n%s</blockquote>",
			categoryEmoji(row.Category),
			html.EscapeString(row.Category),
			html.EscapeString(groupedYuan(model.FormatYuan(row.TotalCents))),
			row.Count,
			share(row.TotalCents, total),
			meter(row.TotalCents, total),
		)
	}
}

func joinCategories(names []string) string {
	lines := make([]string, len(names))
	for i, name := range names {
		lines[i] = categoryEmoji(name) + " " + html.EscapeString(name)
	}
	return strings.Join(lines, "\n")
}

// share 是这一类占该组合计的百分比。不足 1% 不用 < 开头，
// 否则 Telegram 会把 <1% 当成非法 HTML 标签，整条月报发不出去。
func share(part, total int64) string {
	if total <= 0 || part <= 0 {
		return "占 0%"
	}
	pct := part * 100 / total
	if pct == 0 {
		return "不足 1%"
	}
	return fmt.Sprintf("占 %d%%", pct)
}

func balanceEmoji(cents int64) string {
	switch {
	case cents > 0:
		return "💎"
	case cents < 0:
		return "📉"
	default:
		return "⚖️"
	}
}

func typeEmoji(typ string) string {
	if typ == model.TypeIncome {
		return "📥"
	}
	return "📤"
}

// signedYuan 给结余补上正负号。收入和支出本身已经有标题，不再加号。
func signedYuan(cents int64) string {
	raw := groupedYuan(model.FormatYuan(cents))
	if cents > 0 {
		return "+" + raw
	}
	return strings.Replace(raw, "-", "−", 1)
}

// meter 用 8 格表示这一类占该组合计的比例。最大的一类会铺满。
func meter(part, total int64) string {
	const width = 8
	if total <= 0 || part <= 0 {
		return strings.Repeat("▱", width)
	}
	filled := int(part * width / total)
	if filled < 1 {
		filled = 1
	}
	if filled > width {
		filled = width
	}
	return strings.Repeat("▰", filled) + strings.Repeat("▱", width-filled)
}

func categoryEmoji(name string) string {
	switch name {
	case "餐饮":
		return "🍽"
	case "交通":
		return "🚇"
	case "购物":
		return "🛍"
	case "住房":
		return "🏠"
	case "娱乐":
		return "🎬"
	case "医疗":
		return "💊"
	case "教育":
		return "📚"
	case "通讯":
		return "📱"
	case "其他支出":
		return "📦"
	case "工资":
		return "💼"
	case "奖金":
		return "🎁"
	case "理财":
		return "📈"
	case "其他收入":
		return "💰"
	default:
		return "🏷"
	}
}

// groupedYuan 把 8500.00 显示成 8,500.00。18.50 这种不足千元的不变。
func groupedYuan(raw string) string {
	sign := ""
	if strings.HasPrefix(raw, "-") {
		sign = "-"
		raw = raw[1:]
	}
	intPart, frac, ok := strings.Cut(raw, ".")
	if !ok {
		intPart = raw
		frac = "00"
	}
	var groups []string
	for len(intPart) > 3 {
		groups = append([]string{intPart[len(intPart)-3:]}, groups...)
		intPart = intPart[:len(intPart)-3]
	}
	groups = append([]string{intPart}, groups...)
	return sign + strings.Join(groups, ",") + "." + frac
}

func prettyDate(iso string) string {
	parsed, err := time.Parse("2006-01-02", iso)
	if err != nil {
		return iso
	}
	weekdays := []string{"日", "一", "二", "三", "四", "五", "六"}
	return fmt.Sprintf("%d年%d月%d日 周%s", parsed.Year(), int(parsed.Month()), parsed.Day(), weekdays[parsed.Weekday()])
}

func signOf(typ string) string {
	if typ == model.TypeIncome {
		return "+"
	}
	return "−"
}

func monthTitle(now time.Time) string {
	return fmt.Sprintf("%d年%d月", now.Year(), int(now.Month()))
}

func monthTitleFromLabel(label string) string {
	parsed, err := time.Parse("2006-01", label)
	if err != nil {
		return label
	}
	return monthTitle(parsed)
}

func shortDate(iso string) string {
	parsed, err := time.Parse("2006-01-02", iso)
	if err != nil {
		return iso
	}
	return fmt.Sprintf("%d月%d日", int(parsed.Month()), parsed.Day())
}

// thisMonthRange 返回本月第一天和最后一天。列表接口的结束日包含当天。
func thisMonthRange(now time.Time) (from, to string) {
	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	end := start.AddDate(0, 1, -1)
	return start.Format("2006-01-02"), end.Format("2006-01-02")
}

// ParseChatID 把 .env 里的 TELEGRAM_CHAT_ID 变成数字。空字符串表示不限制。
func ParseChatID(raw string) (int64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, nil
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id == 0 {
		return 0, fmt.Errorf("TELEGRAM_CHAT_ID 必须是整数，例如 123456789")
	}
	return id, nil
}
