import { reactive } from 'vue'
import type { Transaction } from './types'

// 全站共用的界面状态：弹窗、抽屉、Toast、确认框都从这里打开。
// 这样任何页面点「记一笔」都是同一个弹窗，不用跳页；
// 保存成功后 dataVersion +1，正在看的页面会自动刷新数据。

export interface ToastItem {
  id: number
  message: string
  tone: 'success' | 'error' | 'info'
  actionLabel?: string
  action?: () => void | Promise<void>
}

interface ConfirmState {
  title: string
  message: string
  confirmLabel: string
  danger: boolean
  resolve: (value: boolean) => void
}

export const ui = reactive({
  toasts: [] as ToastItem[],
  quickAddOpen: false,
  quickAddItem: null as Transaction | null,
  quickAddType: 'expense' as 'expense' | 'income',
  quickAddNonce: 0,
  commandOpen: false,
  shortcutOpen: false,
  confirm: null as ConfirmState | null,
  dataVersion: 0,
})

let toastId = 0

export function toast(
  message: string,
  options: { tone?: ToastItem['tone']; actionLabel?: string; action?: ToastItem['action'] } = {},
) {
  const item: ToastItem = {
    id: ++toastId,
    message,
    tone: options.tone ?? 'success',
    actionLabel: options.actionLabel,
    action: options.action,
  }
  ui.toasts.push(item)
  setTimeout(() => dismissToast(item.id), options.action ? 8000 : 3600)
}

export function dismissToast(id: number) {
  const index = ui.toasts.findIndex((item) => item.id === id)
  if (index >= 0) ui.toasts.splice(index, 1)
}

export function openQuickAdd(item: Transaction | null = null, type: 'expense' | 'income' = 'expense') {
  ui.quickAddItem = item
  ui.quickAddType = item?.type ?? type
  ui.quickAddNonce += 1
  ui.quickAddOpen = true
}

export function closeQuickAdd() {
  ui.quickAddOpen = false
}

export function bumpData() {
  ui.dataVersion += 1
}

export function confirmDialog(options: {
  title: string
  message: string
  confirmLabel?: string
  danger?: boolean
}): Promise<boolean> {
  return new Promise((resolve) => {
    ui.confirm = {
      title: options.title,
      message: options.message,
      confirmLabel: options.confirmLabel ?? '确认',
      danger: options.danger ?? false,
      resolve,
    }
  })
}

export function settleConfirm(value: boolean) {
  ui.confirm?.resolve(value)
  ui.confirm = null
}
