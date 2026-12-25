<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AppModal from './AppModal.vue'
import EntryForm from './EntryForm.vue'
import { bumpData, closeQuickAdd, dismissToast, openQuickAdd, settleConfirm, toast, ui } from '../ui'
import { currentMonth, isMonth } from '../utils'

const route = useRoute()
const router = useRouter()
const month = computed(() => (isMonth(route.query.month) ? route.query.month : currentMonth()))

function onSaved(continueAdding: boolean) {
  bumpData()
  toast(ui.quickAddItem ? '已保存修改' : '已记下')
  if (!continueAdding) closeQuickAdd()
}

// 命令面板：⌘K 打开，搜页面和动作，上下键选择，回车执行。
interface Command {
  label: string
  hint: string
  keywords: string
  run: () => void
}

const commandQuery = ref('')
const commandIndex = ref(0)
const commandInput = ref<HTMLInputElement | null>(null)

const commands = computed<Command[]>(() => [
  { label: '记一笔支出', hint: '弹窗快速记账', keywords: 'new expense add 支出 记账', run: () => openQuickAdd(null, 'expense') },
  { label: '记一笔收入', hint: '弹窗快速记账', keywords: 'new income add 收入 记账', run: () => openQuickAdd(null, 'income') },
  { label: '去概览', hint: '/', keywords: 'overview home 概览 首页', run: () => void router.push({ path: '/', query: { month: month.value } }) },
  { label: '去明细', hint: '/transactions', keywords: 'transactions list 明细 流水', run: () => void router.push({ path: '/transactions', query: { month: month.value } }) },
  { label: '去月报', hint: '/summary', keywords: 'summary month 月报', run: () => void router.push({ path: '/summary', query: { month: month.value } }) },
  { label: '去数据汇总', hint: '/dashboard', keywords: 'dashboard chart 汇总 图表', run: () => void router.push({ path: '/dashboard', query: { month: month.value } }) },
  { label: '导出汇总 CSV', hint: '当前月份真实账本', keywords: 'export csv 导出', run: () => { window.location.href = `/api/dashboard/export.csv?scene=ledger&month=${month.value}` } },
  { label: '快捷键帮助', hint: '?', keywords: 'shortcut help 快捷键 帮助', run: () => { ui.shortcutOpen = true } },
])

const filteredCommands = computed(() => {
  const query = commandQuery.value.trim().toLowerCase()
  if (!query) return commands.value
  return commands.value.filter((item) => `${item.label} ${item.keywords}`.toLowerCase().includes(query))
})

watch(
  () => ui.commandOpen,
  async (open) => {
    if (open) {
      commandQuery.value = ''
      commandIndex.value = 0
      await nextTick()
      commandInput.value?.focus({ preventScroll: true })
    }
  },
)

function runCommand(item: Command) {
  ui.commandOpen = false
  item.run()
}

function onCommandKey(event: KeyboardEvent) {
  if (event.key === 'ArrowDown') {
    event.preventDefault()
    commandIndex.value = Math.min(filteredCommands.value.length - 1, commandIndex.value + 1)
  } else if (event.key === 'ArrowUp') {
    event.preventDefault()
    commandIndex.value = Math.max(0, commandIndex.value - 1)
  } else if (event.key === 'Enter') {
    event.preventDefault()
    const item = filteredCommands.value[commandIndex.value]
    if (item) runCommand(item)
  }
}

async function onToastAction(id: number, action?: () => void | Promise<void>) {
  dismissToast(id)
  await action?.()
}
</script>

<template>
  <!-- 快速记账弹窗：任何页面都能记，不跳页，保存后当前页面自动刷新。 -->
  <AppModal
    :open="ui.quickAddOpen"
    :title="ui.quickAddItem ? '改这笔记账' : '记一笔'"
    subtitle="填完保存，当前页面会自动更新"
    @close="closeQuickAdd"
  >
    <EntryForm
      v-if="ui.quickAddOpen"
      :key="ui.quickAddNonce"
      :initial="ui.quickAddItem"
      :month="month"
      :preset-type="ui.quickAddType"
      @saved="(_item, continueAdding) => onSaved(continueAdding)"
      @cancel="closeQuickAdd"
    />
  </AppModal>

  <!-- 命令面板 -->
  <AppModal :open="ui.commandOpen" title="想去哪、想做什么" subtitle="输入关键词，上下键选择，回车确认" @close="ui.commandOpen = false">
    <input
      ref="commandInput"
      v-model="commandQuery"
      class="command-input"
      placeholder="例如：记账、明细、导出…"
      autocomplete="off"
      @keydown="onCommandKey"
    />
    <div class="command-list">
      <button
        v-for="(item, index) in filteredCommands"
        :key="item.label"
        type="button"
        class="command-item"
        :class="{ active: index === commandIndex }"
        @mouseenter="commandIndex = index"
        @click="runCommand(item)"
      >
        <span>{{ item.label }}</span>
        <small>{{ item.hint }}</small>
      </button>
      <p v-if="!filteredCommands.length" class="empty">没有匹配的动作，换个词试试。</p>
    </div>
  </AppModal>

  <!-- 快捷键帮助 -->
  <AppModal :open="ui.shortcutOpen" title="快捷键" subtitle="键盘党专用，手不用离开键盘" @close="ui.shortcutOpen = false">
    <ul class="shortcut-list">
      <li><kbd>⌘K</kbd> / <kbd>Ctrl K</kbd><span>打开命令面板</span></li>
      <li><kbd>N</kbd><span>快速记一笔</span></li>
      <li><kbd>?</kbd><span>打开这份帮助</span></li>
      <li><kbd>Esc</kbd><span>关闭弹窗和抽屉</span></li>
      <li><kbd>↑</kbd><kbd>↓</kbd><kbd>Enter</kbd><span>命令面板里选择和确认</span></li>
    </ul>
  </AppModal>

  <!-- 通用确认框：删除等危险操作统一走这里 -->
  <AppModal
    :open="Boolean(ui.confirm)"
    :title="ui.confirm?.title ?? ''"
    @close="settleConfirm(false)"
  >
    <p class="confirm-message">{{ ui.confirm?.message }}</p>
    <template #footer>
      <button class="btn ghost" type="button" @click="settleConfirm(false)">取消</button>
      <button
        class="btn"
        :class="{ danger: ui.confirm?.danger }"
        type="button"
        @click="settleConfirm(true)"
      >
        {{ ui.confirm?.confirmLabel }}
      </button>
    </template>
  </AppModal>

  <!-- Toast：右下角小提示，可带撤销按钮 -->
  <div class="toast-host" aria-live="polite">
    <TransitionGroup name="toast">
      <div v-for="item in ui.toasts" :key="item.id" class="toast" :class="item.tone">
        <span>{{ item.tone === 'error' ? '⚠' : '✓' }} {{ item.message }}</span>
        <button
          v-if="item.actionLabel"
          type="button"
          class="toast-action"
          @click="onToastAction(item.id, item.action)"
        >
          {{ item.actionLabel }}
        </button>
        <button type="button" class="toast-close" aria-label="关闭提示" @click="dismissToast(item.id)">×</button>
      </div>
    </TransitionGroup>
  </div>
</template>
