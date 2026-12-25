<script setup lang="ts">
import { onBeforeUnmount, watch } from 'vue'
import { createTransaction, deleteTransaction } from '../api'
import type { Transaction } from '../types'
import { bumpData, confirmDialog, lockScroll, openQuickAdd, toast, unlockScroll } from '../ui'
import { formatCents, today } from '../utils'

const props = defineProps<{ item: Transaction | null }>()
const emit = defineEmits<{ close: [] }>()

function onKey(event: KeyboardEvent) {
  if (event.key === 'Escape') emit('close')
}

watch(
  () => props.item,
  (item, previous) => {
    // 抽屉里换一笔账时不重复锁定，只在打开和关闭时增减计数。
    if (item && !previous) lockScroll()
    else if (!item && previous) unlockScroll()
    if (item) window.addEventListener('keydown', onKey)
    else window.removeEventListener('keydown', onKey)
  },
)

onBeforeUnmount(() => {
  if (props.item) unlockScroll()
  window.removeEventListener('keydown', onKey)
})

function edit() {
  if (!props.item) return
  const item = props.item
  emit('close')
  openQuickAdd(item)
}

async function duplicate() {
  if (!props.item) return
  const item = props.item
  try {
    const copy = await createTransaction({
      type: item.type,
      amount_yuan: item.amount_yuan,
      category: item.category,
      note: item.note,
      occurred_on: today(),
    })
    bumpData()
    emit('close')
    toast('已复制一笔到今天', {
      actionLabel: '撤销',
      action: async () => {
        await deleteTransaction(copy.id)
        bumpData()
      },
    })
  } catch (err) {
    toast(err instanceof Error ? err.message : '复制失败', { tone: 'error' })
  }
}

async function remove() {
  if (!props.item) return
  const item = props.item
  const ok = await confirmDialog({
    title: '删除这笔账？',
    message: `${item.occurred_on} · ${item.category}${item.note ? ' · ' + item.note : ''} · ${formatCents(item.amount_cents)} 元。删错了可以在提示里撤销。`,
    confirmLabel: '确认删除',
    danger: true,
  })
  if (!ok) return
  try {
    await deleteTransaction(item.id)
    bumpData()
    emit('close')
    toast('已删除', {
      actionLabel: '撤销',
      action: async () => {
        await createTransaction({
          type: item.type,
          amount_yuan: item.amount_yuan,
          category: item.category,
          note: item.note,
          occurred_on: item.occurred_on,
        })
        bumpData()
      },
    })
  } catch (err) {
    toast(err instanceof Error ? err.message : '删除失败', { tone: 'error' })
  }
}
</script>

<template>
  <Teleport to="body">
    <Transition name="drawer">
      <div v-if="item" class="drawer-backdrop" @mousedown.self="emit('close')">
        <aside class="drawer" role="dialog" aria-modal="true" aria-label="账目详情">
          <header class="modal-head">
            <div>
              <h2>{{ item.category }}</h2>
              <p>{{ item.occurred_on }} · {{ item.type_label }}</p>
            </div>
            <button class="icon-btn" type="button" aria-label="关闭" @click="emit('close')">×</button>
          </header>

          <div class="drawer-amount" :class="item.type === 'income' ? 'pos' : 'neg'">
            {{ item.type === 'income' ? '+' : '−' }}{{ formatCents(item.amount_cents) }}
            <span class="kpi-unit">元</span>
          </div>

          <dl class="detail-list">
            <div><dt>类型</dt><dd>{{ item.type_label }}</dd></div>
            <div><dt>分类</dt><dd>{{ item.category }}</dd></div>
            <div><dt>日期</dt><dd>{{ item.occurred_on }}</dd></div>
            <div><dt>备注</dt><dd>{{ item.note || '（无）' }}</dd></div>
            <div><dt>记账编号</dt><dd>#{{ item.id }}</dd></div>
          </dl>

          <div class="drawer-actions">
            <button class="btn" type="button" @click="edit">修改</button>
            <button class="btn ghost" type="button" @click="duplicate">复制一笔到今天</button>
            <button class="btn ghost danger-text" type="button" @click="remove">删除</button>
          </div>
        </aside>
      </div>
    </Transition>
  </Teleport>
</template>
