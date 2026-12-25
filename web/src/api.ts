import type {
  Categories,
  Dashboard,
  MonthSummary,
  Scene,
  Transaction,
  TransactionInput,
  TransactionPage,
} from './types'

// 后端统一返回 { ok, data } 或 { ok: false, error }，所有页面共用这一层。
interface ApiResult<T> {
  ok: boolean
  data?: T
  error?: string
}

async function api<T>(path: string, options?: RequestInit): Promise<T> {
  let response: Response
  try {
    response = await fetch(path, options)
  } catch {
    throw new Error('网络异常，确认 Gin 服务已经启动')
  }
  let result: ApiResult<T>
  try {
    result = (await response.json()) as ApiResult<T>
  } catch {
    throw new Error('接口没有返回 JSON')
  }
  if (!response.ok || !result.ok || result.data === undefined) {
    throw new Error(result.error || `接口返回 ${response.status}`)
  }
  return result.data
}

function jsonOptions(method: string, payload: TransactionInput): RequestInit {
  return {
    method,
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  }
}

export function fetchSummary(month: string): Promise<MonthSummary> {
  return api(`/api/summary?month=${encodeURIComponent(month)}`)
}

export interface TransactionQuery {
  from: string
  to: string
  page: number
  pageSize: number
  type?: string
  category?: string
  keyword?: string
}

export function fetchTransactions(query: TransactionQuery): Promise<TransactionPage> {
  const params = new URLSearchParams({
    from: query.from,
    to: query.to,
    page: String(query.page),
    page_size: String(query.pageSize),
  })
  if (query.type) params.set('type', query.type)
  if (query.category) params.set('category', query.category)
  if (query.keyword) params.set('q', query.keyword)
  return api(`/api/transactions?${params}`)
}

export function fetchTransaction(id: number): Promise<Transaction> {
  return api(`/api/transactions/${id}`)
}

export function createTransaction(payload: TransactionInput): Promise<Transaction> {
  return api('/api/transactions', jsonOptions('POST', payload))
}

export function updateTransaction(id: number, payload: TransactionInput): Promise<Transaction> {
  return api(`/api/transactions/${id}`, jsonOptions('PUT', payload))
}

export function deleteTransaction(id: number): Promise<{ deleted: boolean; id: number }> {
  return api(`/api/transactions/${id}`, { method: 'DELETE' })
}

export function fetchCategories(): Promise<Categories> {
  return api('/api/categories')
}

export function fetchDashboard(scene: Scene, month: string): Promise<Dashboard> {
  const query = new URLSearchParams({ scene, month })
  return api(`/api/dashboard?${query}`)
}

export function dashboardCsvUrl(scene: Scene, month: string): string {
  const query = new URLSearchParams({ scene, month })
  return `/api/dashboard/export.csv?${query}`
}
