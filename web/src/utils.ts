export function pad(value: number): string {
  return String(value).padStart(2, '0')
}

export function currentMonth(): string {
  const now = new Date()
  return `${now.getFullYear()}-${pad(now.getMonth() + 1)}`
}

export function today(): string {
  const now = new Date()
  return `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`
}

export function isMonth(value: unknown): value is string {
  return typeof value === 'string' && /^\d{4}-\d{2}$/.test(value)
}

export function monthLabel(month: string): string {
  const [year, value] = month.split('-')
  return `${year}年${Number(value)}月`
}

export function monthRange(month: string): { from: string; to: string } {
  const [year, value] = month.split('-').map(Number)
  const last = new Date(year, value, 0).getDate()
  return { from: `${month}-01`, to: `${month}-${pad(last)}` }
}

// 金额在后端用整数「分」保存，前端显示时再换成元，避免浮点误差。
export function formatCents(cents: number): string {
  const sign = cents < 0 ? '-' : ''
  const value = Math.abs(cents)
  return `${sign}${Math.floor(value / 100).toLocaleString('zh-CN')}.${pad(value % 100)}`
}

export function formatYuan(value: number): string {
  return value.toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}
