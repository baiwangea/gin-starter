<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import LoadingState from '../components/LoadingState.vue'
import MonthPicker from '../components/MonthPicker.vue'
import TransactionRow from '../components/TransactionRow.vue'
import { deleteTransaction, fetchCategories, fetchTransactions } from '../api'
import type { Categories, Transaction } from '../types'
import { useMonth } from '../useMonth'
import { monthRange } from '../utils'

const month = useMonth()
const items = ref<Transaction[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 10
const type = ref('')
const category = ref('')
const keyword = ref('')
const categories = ref<Categories>({ expense: [], income: [] })
const loading = ref(true)
const error = ref('')
const status = ref('')
const confirmingId = ref<number | null>(null)
const deletingId = ref<number | null>(null)
let keywordTimer: ReturnType<typeof setTimeout> | undefined

const pages = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))
const categoryOptions = computed(() => {
  if (type.value === 'expense') return categories.value.expense
  if (type.value === 'income') return categories.value.income
  return [...categories.value.expense, ...categories.value.income]
})

async function load() {
  loading.value = true
  error.value = ''
  try {
    const data = await fetchTransactions({
      ...monthRange(month.value),
      page: page.value,
      pageSize,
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
  } catch (err) {
    error.value = err instanceof Error ? err.message : '加载失败'
  } finally {
    loading.value = false
  }
}

function resetAndLoad() {
  page.value = 1
  status.value = ''
  void load()
}

watch(month, resetAndLoad)
watch(type, () => {
  if (category.value && !categoryOptions.value.includes(category.value)) category.value = ''
  resetAndLoad()
})
watch(category, resetAndLoad)
watch(keyword, () => {
  clearTimeout(keywordTimer)
  keywordTimer = setTimeout(resetAndLoad, 300)
})

async function remove(item: Transaction) {
  deletingId.value = item.id
  try {
    await deleteTransaction(item.id)
    confirmingId.value = null
    status.value = `已删除「${item.category}${item.note ? ' · ' + item.note : ''}」`
    await load()
  } catch (err) {
    error.value = err instanceof Error ? err.message : '删除失败'
  } finally {
    deletingId.value = null
  }
}

onMounted(async () => {
  try {
    categories.value = await fetchCategories()
  } catch {
    // 分类拉不到时不挡住明细，筛选框只是少几个选项。
  }
  await load()
})
</script>

<template>
  <main class="page">
    <section class="hero rise">
      <div>
        <p class="eyebrow">流水</p>
        <h1>明细</h1>
        <p class="hero-sub">搜备注、按类型和分类筛，改错了点修改，手滑删除前会再确认一次。</p>
      </div>
      <div class="controls">
        <MonthPicker v-model="month" />
        <RouterLink class="btn" :to="{ path: '/transactions/new', query: { month } }">＋ 记一笔</RouterLink>
      </div>
    </section>

    <section class="panel filter-panel rise" aria-label="筛选">
      <div class="segmented" role="group" aria-label="类型">
        <button type="button" :class="{ active: type === '' }" @click="type = ''">全部</button>
        <button type="button" :class="{ active: type === 'expense' }" @click="type = 'expense'">支出</button>
        <button type="button" :class="{ active: type === 'income' }" @click="type = 'income'">收入</button>
      </div>
      <label class="filter-field">
        <span>分类</span>
        <select v-model="category">
          <option value="">全部分类</option>
          <option v-for="name in categoryOptions" :key="name" :value="name">{{ name }}</option>
        </select>
      </label>
      <label class="filter-field grow">
        <span>搜索备注</span>
        <input v-model="keyword" type="search" placeholder="例如：午餐" autocomplete="off" />
      </label>
    </section>

    <p v-if="status" class="status-banner rise" role="status">✓ {{ status }}</p>
    <LoadingState v-if="loading && !items.length" text="正在翻账本…" />
    <div v-else-if="error" class="panel error-panel" role="alert">
      <h2>数据没加载出来</h2>
      <p>{{ error }}</p>
      <button class="btn" type="button" @click="load">重试</button>
    </div>

    <section v-else class="panel rise">
      <div class="panel-head">
        <div>
          <h2>共 {{ total }} 笔</h2>
          <p v-if="loading">正在刷新…</p>
          <p v-else>第 {{ page }} / {{ pages }} 页</p>
        </div>
      </div>

      <div v-if="items.length" class="tx-list">
        <TransactionRow v-for="item in items" :key="item.id" :item="item" :month="month">
          <template #actions>
            <span v-if="confirmingId === item.id" class="confirm-box">
              <button class="text-link danger" type="button" :disabled="deletingId === item.id" @click="remove(item)">
                {{ deletingId === item.id ? '删除中…' : '确认删除' }}
              </button>
              <button class="text-link" type="button" @click="confirmingId = null">取消</button>
            </span>
            <button v-else class="text-link danger" type="button" @click="confirmingId = item.id">删除</button>
          </template>
        </TransactionRow>
      </div>
      <div v-else class="empty-state">
        <p>没有符合条件的账。</p>
        <RouterLink class="btn" :to="{ path: '/transactions/new', query: { month } }">记一笔</RouterLink>
      </div>

      <div class="pager">
        <button class="btn ghost" type="button" :disabled="page <= 1 || loading" @click="page--; load()">上一页</button>
        <span>第 {{ page }} / {{ pages }} 页</span>
        <button class="btn ghost" type="button" :disabled="page >= pages || loading" @click="page++; load()">下一页</button>
      </div>
    </section>
  </main>
</template>
