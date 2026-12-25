package model

// Dashboard 是通用汇总页的数据形状。
//
// 前端 Vue 页面只认这份结构，不关心数据来自账本 SQLite，
// 还是来自产品运营、销售、项目这些示例场景。
// 以后接自己的业务时，只要让接口返回同样的字段，页面就能直接复用。
type Dashboard struct {
	Scene         string            `json:"scene"`
	SceneLabel    string            `json:"scene_label"`
	Month         string            `json:"month"`
	PreviousMonth string            `json:"previous_month"`
	TrendLabel    string            `json:"trend_label"`
	UpdatedAt     string            `json:"updated_at"`
	KPIs          []DashboardKPI    `json:"kpis"`
	Trend         []DashboardTrend  `json:"trend"`
	Goal          DashboardGoal     `json:"goal"`
	Categories    []DashboardShare  `json:"categories"`
	Details       []DashboardDetail `json:"details"`
}

// DashboardKPI 是顶部的一张指标卡。
// Format 告诉前端怎么显示 Value：currency 是金额，number 是普通数字，percent 是百分比。
// HasDelta 为 false 时，DeltaPercent 没有意义，前端会显示「暂无上期对比」。
type DashboardKPI struct {
	Key          string    `json:"key"`
	Label        string    `json:"label"`
	Value        float64   `json:"value"`
	Unit         string    `json:"unit"`
	Format       string    `json:"format"`
	DeltaPercent float64   `json:"delta_percent"`
	HasDelta     bool      `json:"has_delta"`
	Sparkline    []float64 `json:"sparkline"`
}

// DashboardTrend 是趋势图里的一天。Previous 是上个月同一天的数值。
type DashboardTrend struct {
	Date     string  `json:"date"`
	Label    string  `json:"label"`
	Current  float64 `json:"current"`
	Previous float64 `json:"previous"`
}

// DashboardGoal 是目标达成环。
type DashboardGoal struct {
	Label   string  `json:"label"`
	Current float64 `json:"current"`
	Target  float64 `json:"target"`
	Percent float64 `json:"percent"`
	Unit    string  `json:"unit"`
}

// DashboardShare 是分类占比条里的一项。
type DashboardShare struct {
	Name         string  `json:"name"`
	Value        float64 `json:"value"`
	SharePercent float64 `json:"share_percent"`
	Count        int     `json:"count"`
}

// DashboardDetail 是明细列表里的一行，可以搜索和排序，也可以导出 CSV。
type DashboardDetail struct {
	Name         string  `json:"name"`
	Value        float64 `json:"value"`
	Unit         string  `json:"unit"`
	DeltaPercent float64 `json:"delta_percent"`
	HasDelta     bool    `json:"has_delta"`
	SharePercent float64 `json:"share_percent"`
	Status       string  `json:"status"`
	Note         string  `json:"note"`
}
