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

/*
 * 企业级滚动锁定：弹窗/抽屉打开时禁止背景滚动，但不能让页面抖。
 * 抖动根源是滚动条消失后页面变宽、内容整体横移。
 * 这里在锁定时量出滚动条宽度，用等宽 padding 补回去，
 * 并把宽度写进 CSS 变量，让悬浮按钮、Toast 等 fixed 元素也保持原位。
 * 计数式锁定支持弹窗套弹窗，全部关闭才恢复。
 */
let lockCount = 0
let savedOverflow = ''
let savedPaddingRight = ''

export function lockScroll() {
  if (lockCount++ > 0) return
  const scrollbarWidth = window.innerWidth - document.documentElement.clientWidth
  savedOverflow = document.body.style.overflow
  savedPaddingRight = document.body.style.paddingRight
  if (scrollbarWidth > 0) {
    document.documentElement.style.setProperty('--scrollbar-width', `${scrollbarWidth}px`)
    document.body.style.paddingRight = `${scrollbarWidth}px`
  }
  document.body.style.overflow = 'hidden'
  document.body.classList.add('scroll-locked')
}

export function unlockScroll() {
  if (lockCount === 0 || --lockCount > 0) return
  document.body.style.overflow = savedOverflow
  document.body.style.paddingRight = savedPaddingRight
  document.documentElement.style.removeProperty('--scrollbar-width')
  document.body.classList.remove('scroll-locked')
}
