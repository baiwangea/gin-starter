<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import NumberFlow from '@number-flow/vue'
import CategoryBars from '../components/CategoryBars.vue'
import CategoryDrilldown from '../components/CategoryDrilldown.vue'
import TransactionDrawer from '../components/TransactionDrawer.vue'
import MonthPicker from '../components/MonthPicker.vue'
import { fetchSummary } from '../api'
import type { CategorySum, MonthSummary, Transaction } from '../types'
import { ui } from '../ui'
import { useMonth } from '../useMonth'
import { formatCents, monthLabel } from '../utils'

const month = useMonth()
const summary = ref<MonthSummary | null>(null)
const loading = ref(true)
const error = ref('')
const drillRow = ref<CategorySum | null>(null)
const drawerItem = ref<Transaction | null>(null)

const expenseRows = computed(() => summary.value?.by_category.filter((row) => row.type === 'expense') ?? [])
const incomeRows = computed(() => summary.value?.by_category.filter((row) => row.type === 'income') ?? [])
const narrative = computed(() => {
  if (!summary.value) return ''
  const balance = summary.value.balance_cents
  const balanceText = balance >= 0 ? `结余 ${formatCents(balance)} 元` : `超支 ${formatCents(-balance)} 元`
  return `${monthLabel(month.value)}收入 ${formatCents(summary.value.income_cents)} 元，支出 ${formatCents(summary.value.expense_cents)} 元，${balanceText}，共 ${summary.value.count} 笔。`
})
const expenseShare = computed(() => {
  if (!summary.value?.income_cents) return 0
  return Math.min(100, (summary.value.expense_cents / summary.value.income_cents) * 100)
})

async function load() {
  loading.value = true
  error.value = ''
  try {
    summary.value = await fetchSummary(month.value)
  } catch (err) {
    error.value = err instanceof Error ? err.message : '加载失败'
  } finally {
    loading.value = false
  }
}

watch(month, load)
watch(() => ui.dataVersion, load)
onMounted(load)
</script>

<template>
  <main class="page">
    <section class="hero rise">
      <div>
        <p class="eyebrow">{{ monthLabel(month) }}</p>
        <h1>月报</h1>
        <p class="hero-sub">{{ narrative || '按分类看这个月的收入和支出。' }}</p>
      </div>
      <div class="controls">
        <MonthPicker v-model="month" />
        <RouterLink class="btn ghost" :to="{ path: '/dashboard', query: { month } }">看汇总图</RouterLink>
      </div>
    </section>

    <div v-if="loading && !summary" class="split-grid" aria-label="加载中">
      <span class="skeleton-card tall"></span>
      <span class="skeleton-card tall"></span>
    </div>
    <div v-else-if="error" class="panel error-panel" role="alert">
      <h2>数据没加载出来</h2>
      <p>{{ error }}</p>
      <button class="btn" type="button" @click="load">重试</button>
    </div>

    <template v-else-if="summary">
      <section class="panel balance-panel rise">
        <div>
          <span class="kpi-label">本月结余</span>
          <div class="figure-value" :class="summary.balance_cents < 0 ? 'neg' : 'pos'">
            <NumberFlow
              :value="summary.balance_cents / 100"
              :format="{ minimumFractionDigits: 2, maximumFractionDigits: 2 }"
            />
            <span class="kpi-unit">元</span>
          </div>
          <p>支出占收入 {{ expenseShare.toFixed(1) }}%</p>
        </div>
        <div class="balance-track" aria-hidden="true">
          <span :style="{ width: `${expenseShare}%` }"></span>
        </div>
      </section>

      <div class="split-grid rise">
        <section class="panel">
          <div class="panel-head">
            <div>
              <h2>支出</h2>
              <p>共 {{ formatCents(summary.expense_cents) }} 元</p>
            </div>
            <span class="total-badge neg">{{ formatCents(summary.expense_cents) }}</span>
          </div>
          <CategoryBars v-if="expenseRows.length" :rows="expenseRows" show-count @select="drillRow = $event" />
          <p v-else class="empty">这个月没有支出。</p>
        </section>

        <section class="panel">
          <div class="panel-head">
            <div>
              <h2>收入</h2>
              <p>共 {{ formatCents(summary.income_cents) }} 元</p>
            </div>
            <span class="total-badge pos">{{ formatCents(summary.income_cents) }}</span>
          </div>
          <CategoryBars v-if="incomeRows.length" :rows="incomeRows" show-count @select="drillRow = $event" />
          <p v-else class="empty">这个月没有收入。</p>
        </section>
      </div>
    </template>

    <CategoryDrilldown :row="drillRow" :month="month" @close="drillRow = null" @select="drawerItem = $event" />
    <TransactionDrawer :item="drawerItem" @close="drawerItem = null" />
  </main>
</template>
