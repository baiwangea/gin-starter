package handler

import (
	"encoding/csv"
	"fmt"
	"hash/fnv"
	"math"
	"math/rand"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"pocket-ledger/internal/model"
	"pocket-ledger/internal/store"

	"github.com/gin-gonic/gin"
)

// Dashboard 返回通用汇总页要的全部数据：KPI、趋势、目标、分类占比和明细。
//
// scene=ledger 时读真实账本。scene=operations、sales、projects 时返回
// 确定性的示例数据，方便把这套页面当模板套到别的业务上。
// month 不传就是当前月，格式和 /api/summary 一样是 YYYY-MM。
func (h *Handler) Dashboard(c *gin.Context) {
	dash, msg, err := h.buildDashboard(c)
	if msg != "" {
		jsonFail(c, http.StatusBadRequest, msg)
		return
	}
	if err != nil {
		dbFail(c, err)
		return
	}
	jsonOK(c, http.StatusOK, dash)
}

// DashboardCSV 把当前场景的明细导出成 CSV，Excel 打开中文不乱码。
func (h *Handler) DashboardCSV(c *gin.Context) {
	dash, msg, err := h.buildDashboard(c)
	if msg != "" {
		jsonFail(c, http.StatusBadRequest, msg)
		return
	}
	if err != nil {
		dbFail(c, err)
		return
	}

	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"dashboard-%s-%s.csv\"", dash.Scene, dash.Month))
	// UTF-8 BOM。没有它，Excel 打开中文经常是乱码。
	_, _ = c.Writer.Write([]byte{0xEF, 0xBB, 0xBF})
	w := csv.NewWriter(c.Writer)
	_ = w.Write([]string{"名称", "数值", "单位", "较上期百分比", "占比百分比", "状态", "备注"})
	for _, row := range dash.Details {
		delta := ""
		if row.HasDelta {
			delta = strconv.FormatFloat(row.DeltaPercent, 'f', 2, 64)
		}
		_ = w.Write([]string{
			csvSafe(row.Name),
			strconv.FormatFloat(row.Value, 'f', 2, 64),
			csvSafe(row.Unit),
			delta,
			strconv.FormatFloat(row.SharePercent, 'f', 2, 64),
			csvSafe(row.Status),
			csvSafe(row.Note),
		})
	}
	w.Flush()
}

// csvSafe 挡住表格公式注入：以 =、+、-、@ 开头的单元格在 Excel 里会被当公式执行。
func csvSafe(s string) string {
	if s != "" && strings.ContainsRune("=+-@", rune(s[0])) {
		return "'" + s
	}
	return s
}

func (h *Handler) buildDashboard(c *gin.Context) (model.Dashboard, string, error) {
	scene := strings.TrimSpace(c.DefaultQuery("scene", "ledger"))
	month, msg := model.ParseMonth(c.Query("month"), time.Now())
	if msg != "" {
		return model.Dashboard{}, msg, nil
	}
	switch scene {
	case "ledger":
		dash, err := h.ledgerDashboard(c, month)
		return dash, "", err
	case "operations", "sales", "projects":
		return exampleDashboard(scene, month), "", nil
	default:
		return model.Dashboard{}, "scene 只能是 ledger、operations、sales 或 projects", nil
	}
}

func previousMonth(month model.Month) model.Month {
	start, _ := time.Parse("2006-01-02", month.Start)
	prev := start.AddDate(0, -1, 0)
	return model.Month{
		Label: prev.Format("2006-01"),
		Start: prev.Format("2006-01-02"),
		End:   month.Start,
	}
}

func daysInMonth(month model.Month) int {
	start, _ := time.Parse("2006-01-02", month.Start)
	end, _ := time.Parse("2006-01-02", month.End)
	return int(end.Sub(start).Hours() / 24)
}

func deltaPercent(current, previous float64) (float64, bool) {
	if previous == 0 {
		return 0, false
	}
	return (current - previous) / math.Abs(previous) * 100, true
}

func centsToYuan(cents int64) float64 {
	return float64(cents) / 100
}

func (h *Handler) ledgerDashboard(c *gin.Context, month model.Month) (model.Dashboard, error) {
	ctx := c.Request.Context()
	prev := previousMonth(month)

	current, err := h.db.Summarize(ctx, month.Start, month.End)
	if err != nil {
		return model.Dashboard{}, err
	}
	previous, err := h.db.Summarize(ctx, prev.Start, prev.End)
	if err != nil {
		return model.Dashboard{}, err
	}
	currentDays, err := h.db.DailySums(ctx, month.Start, month.End)
	if err != nil {
		return model.Dashboard{}, err
	}
	previousDays, err := h.db.DailySums(ctx, prev.Start, prev.End)
	if err != nil {
		return model.Dashboard{}, err
	}

	days := daysInMonth(month)
	byDate := func(rows []store.DailySum) map[string]store.DailySum {
		out := make(map[string]store.DailySum, len(rows))
		for _, row := range rows {
			out[row.Date] = row
		}
		return out
	}
	currentByDate := byDate(currentDays)
	previousByDate := byDate(previousDays)
	start, _ := time.Parse("2006-01-02", month.Start)
	prevStart, _ := time.Parse("2006-01-02", prev.Start)

	trend := make([]model.DashboardTrend, 0, days)
	incomeLine := make([]float64, 0, days)
	expenseLine := make([]float64, 0, days)
	balanceLine := make([]float64, 0, days)
	countLine := make([]float64, 0, days)
	runningBalance := 0.0
	for i := 0; i < days; i++ {
		date := start.AddDate(0, 0, i)
		day := currentByDate[date.Format("2006-01-02")]
		prevDay := previousByDate[prevStart.AddDate(0, 0, i).Format("2006-01-02")]
		income := centsToYuan(day.IncomeCents)
		expense := centsToYuan(day.ExpenseCents)
		runningBalance += income - expense
		incomeLine = append(incomeLine, income)
		expenseLine = append(expenseLine, expense)
		balanceLine = append(balanceLine, runningBalance)
		countLine = append(countLine, float64(day.Count))
		trend = append(trend, model.DashboardTrend{
			Date:     date.Format("2006-01-02"),
			Label:    fmt.Sprintf("%d日", i+1),
			Current:  expense,
			Previous: centsToYuan(prevDay.ExpenseCents),
		})
	}

	count := 0
	for _, row := range current.Categories {
		count += row.Count
	}
	prevCount := 0
	for _, row := range previous.Categories {
		prevCount += row.Count
	}

	kpi := func(key, label string, value, prevValue float64, unit, format string, line []float64) model.DashboardKPI {
		delta, has := deltaPercent(value, prevValue)
		return model.DashboardKPI{
			Key: key, Label: label, Value: value, Unit: unit, Format: format,
			DeltaPercent: delta, HasDelta: has, Sparkline: line,
		}
	}
	balance := centsToYuan(current.IncomeCents - current.ExpenseCents)
	prevBalance := centsToYuan(previous.IncomeCents - previous.ExpenseCents)
	kpis := []model.DashboardKPI{
		kpi("income", "本月收入", centsToYuan(current.IncomeCents), centsToYuan(previous.IncomeCents), "元", "currency", incomeLine),
		kpi("expense", "本月支出", centsToYuan(current.ExpenseCents), centsToYuan(previous.ExpenseCents), "元", "currency", expenseLine),
		kpi("balance", "本月结余", balance, prevBalance, "元", "currency", balanceLine),
		kpi("count", "记账笔数", float64(count), float64(prevCount), "笔", "number", countLine),
	}

	// 分类占比只看支出，回答「钱花在哪」。
	categories := make([]model.DashboardShare, 0)
	for _, row := range current.Categories {
		if row.Type != model.TypeExpense {
			continue
		}
		share := 0.0
		if current.ExpenseCents > 0 {
			share = float64(row.TotalCents) / float64(current.ExpenseCents) * 100
		}
		categories = append(categories, model.DashboardShare{
			Name: row.Category, Value: centsToYuan(row.TotalCents),
			SharePercent: share, Count: row.Count,
		})
	}

	prevByCategory := make(map[string]store.CategorySum, len(previous.Categories))
	for _, row := range previous.Categories {
		prevByCategory[row.Type+"/"+row.Category] = row
	}
	details := make([]model.DashboardDetail, 0, len(current.Categories))
	for _, row := range current.Categories {
		label := "支出"
		total := current.ExpenseCents
		if row.Type == model.TypeIncome {
			label = "收入"
			total = current.IncomeCents
		}
		share := 0.0
		if total > 0 {
			share = float64(row.TotalCents) / float64(total) * 100
		}
		prevRow := prevByCategory[row.Type+"/"+row.Category]
		delta, has := deltaPercent(centsToYuan(row.TotalCents), centsToYuan(prevRow.TotalCents))
		details = append(details, model.DashboardDetail{
			Name: label + " · " + row.Category, Value: centsToYuan(row.TotalCents), Unit: "元",
			DeltaPercent: delta, HasDelta: has, SharePercent: share,
			Status: statusOf(delta, has), Note: fmt.Sprintf("%d 笔", row.Count),
		})
	}
	sort.Slice(details, func(i, j int) bool { return details[i].Value > details[j].Value })

	goalTarget := centsToYuan(current.IncomeCents)
	goalPercent := 0.0
	if goalTarget > 0 {
		goalPercent = centsToYuan(current.ExpenseCents) / goalTarget * 100
	}

	return model.Dashboard{
		Scene: "ledger", SceneLabel: "真实账本", Month: month.Label,
		PreviousMonth: prev.Label, TrendLabel: "每日支出（元）",
		UpdatedAt: time.Now().Format("2006-01-02 15:04"),
		KPIs:      kpis, Trend: trend,
		Goal: model.DashboardGoal{
			Label: "支出占收入", Current: centsToYuan(current.ExpenseCents),
			Target: goalTarget, Percent: goalPercent, Unit: "元",
		},
		Categories: categories, Details: details,
	}, nil
}

func statusOf(delta float64, has bool) string {
	if !has {
		return "新出现"
	}
	if delta > 0.5 {
		return "增长"
	}
	if delta < -0.5 {
		return "下降"
	}
	return "持平"
}

// exampleDashboard 生成示例场景数据。
// 同一个 scene + month 每次算出来的数字都一样，因为随机种子是固定的。
// 这样刷新页面数字不会乱跳，写测试也方便。
func exampleDashboard(scene string, month model.Month) model.Dashboard {
	type sceneSpec struct {
		label      string
		trendLabel string
		kpiLabels  [4]string
		kpiUnits   [4]string
		kpiFormats [4]string
		bases      [4]float64
		goalLabel  string
		categories []string
	}
	specs := map[string]sceneSpec{
		"operations": {
			label: "产品运营", trendLabel: "每日活跃用户",
			kpiLabels:  [4]string{"活跃用户", "新增用户", "付费转化", "留存率"},
			kpiUnits:   [4]string{"人", "人", "人", "%"},
			kpiFormats: [4]string{"number", "number", "number", "percent"},
			bases:      [4]float64{128000, 18400, 3260, 42.6},
			goalLabel:  "月活目标",
			categories: []string{"自然流量", "搜索", "社交分享", "广告投放", "其他渠道"},
		},
		"sales": {
			label: "销售", trendLabel: "每日成交额（元）",
			kpiLabels:  [4]string{"成交额", "订单数", "客单价", "退款率"},
			kpiUnits:   [4]string{"元", "单", "元", "%"},
			kpiFormats: [4]string{"currency", "number", "currency", "percent"},
			bases:      [4]float64{486000, 3920, 124, 2.8},
			goalLabel:  "月销售目标",
			categories: []string{"数码配件", "家居用品", "服饰", "食品", "其他品类"},
		},
		"projects": {
			label: "项目", trendLabel: "每日完成任务",
			kpiLabels:  [4]string{"完成任务", "进行中", "逾期任务", "准时率"},
			kpiUnits:   [4]string{"个", "个", "个", "%"},
			kpiFormats: [4]string{"number", "number", "number", "percent"},
			bases:      [4]float64{286, 47, 9, 88.4},
			goalLabel:  "月交付目标",
			categories: []string{"前端", "后端", "测试", "设计", "运维"},
		},
	}
	spec := specs[scene]

	h := fnv.New64a()
	_, _ = h.Write([]byte(scene + "/" + month.Label))
	rng := rand.New(rand.NewSource(int64(h.Sum64())))

	days := daysInMonth(month)
	start, _ := time.Parse("2006-01-02", month.Start)
	trend := make([]model.DashboardTrend, 0, days)
	dailyBase := spec.bases[0] / float64(days)
	if scene == "operations" {
		dailyBase = spec.bases[0] / 4
	}
	for i := 0; i < days; i++ {
		wave := 1 + 0.18*math.Sin(float64(i)/4.5)
		current := dailyBase * wave * (0.82 + rng.Float64()*0.4)
		previous := dailyBase * wave * (0.72 + rng.Float64()*0.4)
		trend = append(trend, model.DashboardTrend{
			Date:  start.AddDate(0, 0, i).Format("2006-01-02"),
			Label: fmt.Sprintf("%d日", i+1), Current: round2(current), Previous: round2(previous),
		})
	}

	kpis := make([]model.DashboardKPI, 0, 4)
	for i := 0; i < 4; i++ {
		growth := 0.9 + rng.Float64()*0.28
		value := spec.bases[i] * growth
		if spec.kpiFormats[i] == "percent" {
			value = math.Min(99, value)
		}
		prevValue := spec.bases[i] * (0.88 + rng.Float64()*0.2)
		delta, has := deltaPercent(value, prevValue)
		line := make([]float64, 0, days)
		for d := 0; d < days; d++ {
			line = append(line, round2(value/float64(days)*(0.8+rng.Float64()*0.45)))
		}
		kpis = append(kpis, model.DashboardKPI{
			Key: fmt.Sprintf("kpi_%d", i+1), Label: spec.kpiLabels[i],
			Value: round2(value), Unit: spec.kpiUnits[i], Format: spec.kpiFormats[i],
			DeltaPercent: round2(delta), HasDelta: has, Sparkline: line,
		})
	}

	weights := make([]float64, len(spec.categories))
	totalWeight := 0.0
	for i := range weights {
		weights[i] = 0.6 + rng.Float64()
		totalWeight += weights[i]
	}
	categories := make([]model.DashboardShare, 0, len(spec.categories))
	details := make([]model.DashboardDetail, 0, len(spec.categories))
	for i, name := range spec.categories {
		share := weights[i] / totalWeight * 100
		value := kpis[0].Value * share / 100
		delta := -12 + rng.Float64()*30
		categories = append(categories, model.DashboardShare{
			Name: name, Value: round2(value), SharePercent: round2(share),
			Count: int(value / 10),
		})
		details = append(details, model.DashboardDetail{
			Name: name, Value: round2(value), Unit: spec.kpiUnits[0],
			DeltaPercent: round2(delta), HasDelta: true, SharePercent: round2(share),
			Status: statusOf(delta, true), Note: "示例数据",
		})
	}
	sort.Slice(details, func(i, j int) bool { return details[i].Value > details[j].Value })

	goalTarget := spec.bases[0] * 1.15
	return model.Dashboard{
		Scene: scene, SceneLabel: spec.label, Month: month.Label,
		PreviousMonth: previousMonth(month).Label, TrendLabel: spec.trendLabel,
		UpdatedAt: time.Now().Format("2006-01-02 15:04"),
		KPIs:      kpis, Trend: trend,
		Goal: model.DashboardGoal{
			Label: spec.goalLabel, Current: kpis[0].Value, Target: round2(goalTarget),
			Percent: round2(kpis[0].Value / goalTarget * 100), Unit: spec.kpiUnits[0],
		},
		Categories: categories, Details: details,
	}
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
