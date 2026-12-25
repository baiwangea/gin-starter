<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import NumberFlow from '@number-flow/vue'
import CategoryBars from '../components/CategoryBars.vue'
import LoadingState from '../components/LoadingState.vue'
import MonthPicker from '../components/MonthPicker.vue'
import TransactionRow from '../components/TransactionRow.vue'
import { fetchSummary, fetchTransactions } from '../api'
import type { MonthSummary, Transaction } from '../types'
import { useMonth } from '../useMonth'
import { monthLabel, monthRange } from '../utils'

const month = useMonth()
const summary = ref<MonthSummary | null>(null)
const recent = ref<Transaction[]>([])
const loading = ref(true)
const error = ref('')

const figures = computed(() => {
  if (!summary.value) return []
  return [
    { label: '本月结余', value: summary.value.balance_cents / 100, tone: summary.value.balance_cents < 0 ? 'neg' : 'pos', hero: true },
    { label: '本月收入', value: summary.value.income_cents / 100, tone: 'pos', hero: false },
    { label: '本月支出', value: summary.value.expense_cents / 100, tone: 'neg', hero: false },
  ]
})

async function load() {
  loading.value = true
  error.value = ''
  const range = monthRange(month.value)
  try {
    const [summaryData, recentData] = await Promise.all([
      fetchSummary(month.value),
      fetchTransactions({ ...range, page: 1, pageSize: 5 }),
    ])
    summary.value = summaryData
    recent.value = recentData.items
  } catch (err) {
    error.value = err instanceof Error ? err.message : '加载失败'
  } finally {
    loading.value = false
  }
}

watch(month, load)
onMounted(load)
</script>

<template>
  <main class="page">
    <section class="hero rise">
      <div>
        <p class="eyebrow">{{ monthLabel(month) }}</p>
        <h1>概览</h1>
        <p class="hero-sub">这个月进了多少、出了多少，还剩多少，一眼看清。</p>
      </div>
      <div class="controls">
        <MonthPicker v-model="month" />
        <RouterLink class="btn" :to="{ path: '/transactions/new', query: { month } }">＋ 记一笔</RouterLink>
      </div>
    </section>

    <LoadingState v-if="loading && !summary" text="正在整理这个月的账…" />
    <div v-else-if="error" class="panel error-panel" role="alert">
      <h2>数据没加载出来</h2>
      <p>{{ error }}</p>
      <button class="btn" type="button" @click="load">重试</button>
    </div>

    <template v-else-if="summary">
      <section class="figure-grid rise" aria-label="本月收支">
        <article v-for="figure in figures" :key="figure.label" class="figure-card" :class="{ 'kpi-hero': figure.hero }">
          <span class="kpi-label">{{ figure.label }}</span>
          <div class="figure-value" :class="figure.tone">
            <NumberFlow :value="figure.value" :format="{ minimumFractionDigits: 2, maximumFractionDigits: 2 }" />
            <span class="kpi-unit">元</span>
          </div>
          <p v-if="figure.hero" class="figure-note">共 {{ summary.count }} 笔 · 收入减支出</p>
        </article>
      </section>

      <div class="middle-grid rise">
        <section class="panel">
          <div class="panel-head">
            <div>
              <h2>钱花在哪</h2>
              <p>按分类看本月收支，条越长金额越大。</p>
            </div>
            <RouterLink class="text-link" :to="{ path: '/summary', query: { month } }">看月报 →</RouterLink>
          </div>
          <CategoryBars v-if="summary.by_category.length" :rows="summary.by_category" show-count />
          <div v-else class="empty-state">
            <p>这个月还没有账。</p>
            <RouterLink class="btn" :to="{ path: '/transactions/new', query: { month } }">记下第一笔</RouterLink>
          </div>
        </section>

        <section class="panel">
          <div class="panel-head">
            <div>
              <h2>最近记的</h2>
              <p>最新 5 笔，点修改可以直接改。</p>
            </div>
            <RouterLink class="text-link" :to="{ path: '/transactions', query: { month } }">全部明细 →</RouterLink>
          </div>
          <div v-if="recent.length" class="tx-list">
            <TransactionRow v-for="item in recent" :key="item.id" :item="item" :month="month" />
          </div>
          <p v-else class="empty">记下一笔之后，会出现在这里。</p>
        </section>
      </div>
    </template>
  </main>
</template>
