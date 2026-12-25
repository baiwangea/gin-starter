// 这份类型和后端 internal/model/dashboard.go 一一对应。
// 后端改字段名时，这里也要跟着改，TypeScript 会在构建时提醒你。
export interface DashboardKpi {
  key: string
  label: string
  value: number
  unit: string
  format: 'currency' | 'number' | 'percent'
  delta_percent: number
  has_delta: boolean
  sparkline: number[]
}

export interface DashboardTrend {
  date: string
  label: string
  current: number
  previous: number
}

export interface DashboardGoal {
  label: string
  current: number
  target: number
  percent: number
  unit: string
}

export interface DashboardShare {
  name: string
  value: number
  share_percent: number
  count: number
}

export interface DashboardDetail {
  name: string
  value: number
  unit: string
  delta_percent: number
  has_delta: boolean
  share_percent: number
  status: string
  note: string
}

export interface Dashboard {
  scene: string
  scene_label: string
  month: string
  previous_month: string
  trend_label: string
  updated_at: string
  kpis: DashboardKpi[]
  trend: DashboardTrend[]
  goal: DashboardGoal
  categories: DashboardShare[]
  details: DashboardDetail[]
}

export type Scene = 'ledger' | 'operations' | 'sales' | 'projects'

// 账本接口的类型，和 internal/model/transaction.go、handler 的汇总响应对应。
export interface Transaction {
  id: number
  type: 'expense' | 'income'
  type_label: string
  amount_cents: number
  amount_yuan: string
  category: string
  note: string
  occurred_on: string
  created_at: string
  updated_at: string
}

export interface TransactionPage {
  items: Transaction[]
  total: number
  page: number
  page_size: number
}

export interface CategorySum {
  type: 'expense' | 'income'
  type_label: string
  category: string
  total_cents: number
  total_yuan: string
  count: number
}

export interface MonthSummary {
  month: string
  income_cents: number
  expense_cents: number
  balance_cents: number
  income_yuan: string
  expense_yuan: string
  balance_yuan: string
  count: number
  by_category: CategorySum[]
}

export interface Categories {
  expense: string[]
  income: string[]
}

export interface TransactionInput {
  type: 'expense' | 'income'
  amount_yuan: string
  category: string
  note: string
  occurred_on: string
}
