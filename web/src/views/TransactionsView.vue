<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import DatePicker from '../components/DatePicker.vue'
import MonthPicker from '../components/MonthPicker.vue'
import TransactionDrawer from '../components/TransactionDrawer.vue'
import TransactionRow from '../components/TransactionRow.vue'
import { createTransaction, deleteTransaction, fetchCategories, fetchTransactions } from '../api'
import type { Categories, Transaction } from '../types'
import { bumpData, confirmDialog, openQuickAdd, toast, ui } from '../ui'
import { useMonth } from '../useMonth'
import { monthRange, pad, today } from '../utils'

const route = useRoute()
const month = useMonth()
const items = ref<Transaction[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(10)
const type = ref(typeof route.query.type === 'string' ? route.query.type : '')
const category = ref(typeof route.query.category === 'string' ? route.query.category : '')
const keyword = ref('')
const dateFrom = ref('')
const dateTo = ref('')
const sort = ref<'date-desc' | 'date-asc' | 'amount-desc' | 'amount-asc'>('date-desc')
const categories = ref<Categories>({ expense: [], income: [] })
const loading = ref(true)
const error = ref('')
const drawerItem = ref<Transaction | null>(null)
const selected = ref<Set<number>>(new Set())
const filterOpen = ref(false)
const filterRoot = ref<HTMLElement | null>(null)
const filterStyle = ref<Record<string, string>>({})
let keywordTimer: ReturnType<typeof setTimeout> | undefined

const pages = computed(() => Math.max(1, Math.ceil(total.value / pageSize.value)))
const categoryOptions = computed(() => {
  if (type.value === 'expense') return categories.value.expense
  if (type.value === 'income') return categories.value.income
  return [...categories.value.expense, ...categories.value.income]
})
const visibleItems = computed(() => {
  const rows = [...items.value]
  if (sort.value === 'amount-desc') rows.sort((a, b) => b.amount_cents - a.amount_cents)
  if (sort.value === 'amount-asc') rows.sort((a, b) => a.amount_cents - b.amount_cents)
  if (sort.value === 'date-asc') rows.sort((a, b) => a.occurred_on.localeCompare(b.occurred_on))
  return rows
})
const effectiveRange = computed(() => {
  const range = monthRange(month.value)
  let from = dateFrom.value || range.from
  let to = dateTo.value || range.to
  if (from > to) [from, to] = [to, from]
  return { from, to }
})

function setRange(from: string, to: string) {
  dateFrom.value = from
  dateTo.value = to
}

function quickRange(kind: 'month' | '7d' | '30d' | 'last-month' | 'year') {
  const now = new Date()
  const fmt = (date: Date) => `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`
  if (kind === 'month') setRange('', '')
  if (kind === '7d') { const start = new Date(now); start.setDate(now.getDate() - 6); setRange(fmt(start), today()) }
  if (kind === '30d') { const start = new Date(now); start.setDate(now.getDate() - 29); setRange(fmt(start), today()) }
  if (kind === 'last-month') {
    const first = new Date(now.getFullYear(), now.getMonth() - 1, 1)
    const last = new Date(now.getFullYear(), now.getMonth(), 0)
    setRange(fmt(first), fmt(last))
  }
  if (kind === 'year') setRange(`${now.getFullYear()}-01-01`, today())
}

const activeFilters = computed(() => {
  const chips: { key: string; label: string; clear: () => void }[] = []
  if (type.value) chips.push({ key: 'type', label: type.value === 'expense' ? '支出' : '收入', clear: () => { type.value = '' } })
  if (category.value) chips.push({ key: 'category', label: category.value, clear: () => { category.value = '' } })
  if (keyword.value.trim()) chips.push({ key: 'keyword', label: `“${keyword.value.trim()}”`, clear: () => { keyword.value = '' } })
  if (dateFrom.value || dateTo.value) {
    chips.push({
      key: 'date',
      label: `${effectiveRange.value.from} 至 ${effectiveRange.value.to}`,
      clear: () => setRange('', ''),
    })
  }
  return chips
})
const selectedItems = computed(() => items.value.filter((item) => selected.value.has(item.id)))
const allSelected = computed(() => items.value.length > 0 && selectedItems.value.length === items.value.length)

async function load() {
  loading.value = true
  error.value = ''
  try {
    const data = await fetchTransactions({
      ...effectiveRange.value,
      page: page.value,
      pageSize: pageSize.value,
      type: type.value || undefined,
      category: category.value || undefined,
      keyword: keyword.value.trim() || undefined,
    })
    if (!data.items.length && page.value > 1) {
      page.value -= 1
      return load()
    }
    items.value = data.items
    total.value = data.total
    selected.value = new Set([...selected.value].filter((id) => data.items.some((item) => item.id === id)))
  } catch (err) {
    error.value = err instanceof Error ? err.message : '加载失败'
  } finally {
    loading.value = false
  }
}

function resetAndLoad() {
  page.value = 1
  void load()
}

watch(month, resetAndLoad)
watch(() => ui.dataVersion, load)
watch(type, () => {
  if (category.value && !categoryOptions.value.includes(category.value)) category.value = ''
  resetAndLoad()
})
watch(category, resetAndLoad)
watch([dateFrom, dateTo], resetAndLoad)
watch(pageSize, resetAndLoad)
watch(keyword, () => {
  clearTimeout(keywordTimer)
  keywordTimer = setTimeout(resetAndLoad, 300)
})

function toggleSelected(item: Transaction, checked: boolean) {
  const next = new Set(selected.value)
  if (checked) next.add(item.id)
  else next.delete(item.id)
  selected.value = next
}

function toggleAll(checked: boolean) {
  selected.value = checked ? new Set(items.value.map((item) => item.id)) : new Set()
}

async function removeOne(item: Transaction) {
  const ok = await confirmDialog({
    title: '删除这笔账？',
    message: `${item.occurred_on} · ${item.category}${item.note ? ' · ' + item.note : ''}。删错了可以在提示里撤销。`,
    confirmLabel: '确认删除',
    danger: true,
  })
  if (!ok) return
  try {
    await deleteTransaction(item.id)
    bumpData()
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

async function removeSelected() {
  const rows = selectedItems.value
  if (!rows.length) return
  const ok = await confirmDialog({
    title: `删除选中的 ${rows.length} 笔？`,
    message: '删除后可以在提示里一键撤销，恢复这几笔账。',
    confirmLabel: `删除 ${rows.length} 笔`,
    danger: true,
  })
  if (!ok) return
  try {
    for (const item of rows) await deleteTransaction(item.id)
    selected.value = new Set()
    bumpData()
    toast(`已删除 ${rows.length} 笔`, {
      actionLabel: '撤销',
      action: async () => {
        for (const item of rows) {
          await createTransaction({
            type: item.type,
            amount_yuan: item.amount_yuan,
            category: item.category,
            note: item.note,
            occurred_on: item.occurred_on,
          })
        }
        bumpData()
      },
    })
  } catch (err) {
    toast(err instanceof Error ? err.message : '批量删除失败', { tone: 'error' })
  }
}

function clearFilters() {
  type.value = ''
  category.value = ''
  keyword.value = ''
  setRange('', '')
}

async function toggleFilter() {
  filterOpen.value = !filterOpen.value
  if (!filterOpen.value) return
  await new Promise((resolve) => requestAnimationFrame(resolve))
  const rect = filterRoot.value?.getBoundingClientRect()
  if (!rect) return
  const width = Math.min(340, window.innerWidth - 24)
  const left = Math.min(Math.max(12, rect.right - width), window.innerWidth - width - 12)
  const top = Math.min(rect.bottom + 8, window.innerHeight - 520)
  filterStyle.value = { left: `${left}px`, top: `${Math.max(12, top)}px`, width: `${width}px` }
}

function onDocumentClick(event: MouseEvent) {
  const target = event.target as HTMLElement
  if (filterRoot.value && !filterRoot.value.contains(target) && !target.closest('.filter-pop') && !target.closest('.date-pop')) filterOpen.value = false
}

onMounted(async () => {
  document.addEventListener('mousedown', onDocumentClick)
  try {
    categories.value = await fetchCategories()
  } catch {
    // 分类拉不到时不挡住明细。
  }
  await load()
})
onBeforeUnmount(() => document.removeEventListener('mousedown', onDocumentClick))
</script>

<template>
  <main class="page">
    <section class="hero rise">
      <div>
        <p class="eyebrow">流水</p>
        <h1>明细</h1>
        <p class="hero-sub">按备注、分类、日期范围搜；点任意一笔打开详情，勾选多笔可以批量删除。</p>
      </div>
      <div class="controls">
        <MonthPicker v-model="month" />
        <button class="btn" type="button" @click="openQuickAdd()">＋ 记一笔</button>
      </div>
    </section>

    <section class="panel filter-panel rise" aria-label="筛选">
      <div class="segmented" role="group" aria-label="类型">
        <button type="button" :class="{ active: type === '' }" @click="type = ''">全部</button>
        <button type="button" :class="{ active: type === 'expense' }" @click="type = 'expense'">支出</button>
        <button type="button" :class="{ active: type === 'income' }" @click="type = 'income'">收入</button>
      </div>
      <label class="filter-field grow">
        <span>搜索备注</span>
        <input v-model="keyword" type="search" placeholder="例如：午餐" autocomplete="off" />
      </label>

      <div ref="filterRoot" class="filter-pop-wrap">
        <button class="btn ghost" type="button" :aria-expanded="filterOpen" @click="toggleFilter">
          高级筛选 {{ activeFilters.length ? `(${activeFilters.length})` : '' }} ▾
        </button>
        <Teleport to="body">
        <Transition name="pop">
          <div v-if="filterOpen" class="filter-pop fixed-pop" :style="filterStyle">
            <label class="filter-field">
              <span>分类</span>
              <select v-model="category">
                <option value="">全部分类</option>
                <option v-for="name in categoryOptions" :key="name" :value="name">{{ name }}</option>
              </select>
            </label>
            <label class="filter-field">
              <span>排序（本页）</span>
              <select v-model="sort">
                <option value="date-desc">日期从新到旧</option>
                <option value="date-asc">日期从旧到新</option>
                <option value="amount-desc">金额从大到小</option>
                <option value="amount-asc">金额从小到大</option>
              </select>
            </label>
            <label class="filter-field">
              <span>每页笔数</span>
              <select v-model.number="pageSize">
                <option :value="10">10 笔</option>
                <option :value="20">20 笔</option>
                <option :value="50">50 笔</option>
              </select>
            </label>
            <div class="filter-field">
              <span>日期范围（不选就是当前月份）</span>
              <div class="chip-row mini">
                <button type="button" class="chip small" @click="quickRange('month')">本月</button>
                <button type="button" class="chip small" @click="quickRange('7d')">最近7天</button>
                <button type="button" class="chip small" @click="quickRange('30d')">最近30天</button>
                <button type="button" class="chip small" @click="quickRange('last-month')">上个月</button>
                <button type="button" class="chip small" @click="quickRange('year')">今年</button>
              </div>
              <div class="date-range">
                <DatePicker v-model="dateFrom" placeholder="开始日期" clearable />
                <span>至</span>
                <DatePicker v-model="dateTo" placeholder="结束日期" clearable />
              </div>
            </div>
            <button class="btn ghost" type="button" @click="clearFilters">清空全部筛选</button>
          </div>
        </Transition>
        </Teleport>
      </div>
    </section>

    <div v-if="activeFilters.length" class="filter-chips rise">
      <span>正在筛选：</span>
      <button v-for="chip in activeFilters" :key="chip.key" type="button" class="chip active" @click="chip.clear()">
        {{ chip.label }} ×
      </button>
      <button type="button" class="text-link" @click="clearFilters">全部清空</button>
    </div>

    <Transition name="pop">
      <div v-if="selectedItems.length" class="bulk-bar">
        <strong>已选 {{ selectedItems.length }} 笔</strong>
        <button class="btn danger" type="button" @click="removeSelected">批量删除</button>
        <button class="btn ghost" type="button" @click="selected = new Set()">取消选择</button>
      </div>
    </Transition>

    <div v-if="loading && !items.length" class="panel skeleton-list" aria-label="加载中">
      <span v-for="i in 6" :key="i" class="skeleton-row"></span>
    </div>
    <div v-else-if="error" class="panel error-panel" role="alert">
      <h2>数据没加载出来</h2>
      <p>{{ error }}</p>
      <button class="btn" type="button" @click="load">重试</button>
    </div>

    <section v-else class="panel rise">
      <div class="panel-head">
        <div>
          <h2>共 {{ total }} 笔</h2>
          <p>{{ loading ? '正在刷新…' : `第 ${page} / ${pages} 页` }}</p>
        </div>
        <label v-if="items.length" class="select-all">
          <input type="checkbox" :checked="allSelected" @change="toggleAll(($event.target as HTMLInputElement).checked)" />
          全选本页
        </label>
      </div>

      <div v-if="visibleItems.length" class="tx-list">
        <TransactionRow
          v-for="item in visibleItems"
          :key="item.id"
          :item="item"
          :month="month"
          selectable
          :selected="selected.has(item.id)"
          @select="drawerItem = $event"
          @toggle="toggleSelected"
        >
          <template #actions>
            <button class="text-link" type="button" @click="openQuickAdd(item)">修改</button>
            <button class="text-link danger" type="button" @click="removeOne(item)">删除</button>
          </template>
        </TransactionRow>
      </div>
      <div v-else class="empty-state">
        <p>没有符合条件的账。</p>
        <div class="actions center">
          <button class="btn" type="button" @click="openQuickAdd()">记一笔</button>
          <button v-if="activeFilters.length" class="btn ghost" type="button" @click="clearFilters">清空筛选</button>
        </div>
      </div>

      <div class="pager">
        <button class="btn ghost" type="button" :disabled="page <= 1 || loading" @click="page--; load()">上一页</button>
        <span>第 {{ page }} / {{ pages }} 页</span>
        <button class="btn ghost" type="button" :disabled="page >= pages || loading" @click="page++; load()">下一页</button>
      </div>
    </section>

    <TransactionDrawer :item="drawerItem" @close="drawerItem = null" />
  </main>
</template>
