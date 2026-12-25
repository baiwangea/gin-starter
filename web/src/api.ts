import type { Dashboard, Scene } from './types'

// 后端统一返回 { ok, data } 或 { ok: false, error }，和账本其它接口一样。
interface ApiResult<T> {
  ok: boolean
  data?: T
  error?: string
}

export async function fetchDashboard(scene: Scene, month: string): Promise<Dashboard> {
  const query = new URLSearchParams({ scene, month })
  const response = await fetch(`/api/dashboard?${query}`)
  const result = (await response.json()) as ApiResult<Dashboard>
  if (!response.ok || !result.ok || !result.data) {
    throw new Error(result.error || `接口返回 ${response.status}`)
  }
  return result.data
}

export function dashboardCsvUrl(scene: Scene, month: string): string {
  const query = new URLSearchParams({ scene, month })
  return `/api/dashboard/export.csv?${query}`
}
