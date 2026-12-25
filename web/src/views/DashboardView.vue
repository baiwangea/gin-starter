<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import KpiCard from '../components/KpiCard.vue'
import TrendChart from '../components/TrendChart.vue'
import AppModal from '../components/AppModal.vue'
import MonthPicker from '../components/MonthPicker.vue'
import { dashboardCsvUrl, fetchDashboard } from '../api'
import type { Dashboard, DashboardDetail, Scene } from '../types'
import { toast, ui } from '../ui'

const scenes: { value: Scene; label: string }[] = [
  { value: 'ledger', label: '真实账本' },
  { value: 'operations', label: '产品运营' },
  { value: 'sales', label: '销售' },
  { value: 'projects', label: '项目' },
]

function currentMonth(): string {
  const now = new Date()
  return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}`
}

const route = useRoute()
const router = useRouter()
const scene = ref<Scene>('ledger')
const month = ref(typeof route.query.month === 'string' && /^\d{4}-\d{2}$/.test(route.query.month) ? route.query.month : currentMonth())
const dashboard = ref<Dashboard | null>(null)
const loading = ref(false)
const error = ref('')
const keyword = ref('')
const sortBy = ref<'value' | 'delta'>('value')
const copied = ref(false)
const selectedDetail = ref<DashboardDetail | null>(null)

async function load() {
  loading.value = true
  error.value = ''
  try {
    // 故意留一点最短等待，让加载动画能被看见，而不是一闪而过。
    const [data] = await Promise.all([
      fetchDashboard(scene.value, month.value),
      new Promise((resolve) => setTimeout(resolve, 350)),
    ])
    dashboard.value = data
  } catch (err) {
    error.value = err instanceof Error ? err.message : '加载失败'
  } finally {
    loading.value = false
  }
}

watch(month, (value) => router.replace({ query: { ...route.query, month: value } }))
watch([scene, month], load)
watch(() => ui.dataVersion, load)
onMounted(load)

const details = computed(() => {
  const rows = (dashboard.value?.details ?? []).filter((row) =>
    row.name.toLowerCase().includes(keyword.value.trim().toLowerCase()),
  )
  return [...rows].sort((a, b) =>
    sortBy.value === 'value' ? b.value - a.value : b.delta_percent - a.delta_percent,
  )
})

const goalDash = computed(() => {
  const percent = Math.max(0, Math.min(100, dashboard.value?.goal.percent ?? 0))
  const circumference = 2 * Math.PI * 42
  return `${(percent / 100) * circumference} ${circumference}`
})

function format(value: number): string {
  return value.toLocaleString('zh-CN', { maximumFractionDigits: 2 })
}

async function copyApiConfig() {
  const text = [
    `GET /api/dashboard?scene=${scene.value}&month=${month.value}`,
    '返回 { ok: true, data: { kpis, trend, goal, categories, details } }',
    '把 scene 换成你的业务，或者让后端按 internal/model/dashboard.go 的结构返回数据，页面即可复用。',
  ].join('\n')
  await navigator.clipboard.writeText(text)
  copied.value = true
    toast('接口说明已复制')
  setTimeout(() => (copied.value = false), 1800)
}
</script>

<template>
  <main class="page dashboard-page">
    <section class="hero dashboard-hero rise">
      <div>
        <p class="eyebrow">Vue 前端 · Go + Gin 后端</p>
        <h1>数据汇总</h1>
        <p class="hero-sub">
          一套可复用的汇总模板：KPI 卡片、趋势图、目标环、分类占比和明细列表。
          默认读真实账本，也可以切到示例场景看它套到别的业务上长什么样。
        </p>
      </div>
      <div class="controls">
        <div class="segmented" role="tablist" aria-label="场景">
          <button
            v-for="item in scenes"
            :key="item.value"
            type="button"
            :class="{ active: scene === item.value }"
            @click="scene = item.value"
          >
            {{ item.label }}
          </button>
        </div>
        <MonthPicker v-model="month" />
        <button class="btn ghost refresh" type="button" :disabled="loading" @click="load">
          <span class="refresh-icon" aria-hidden="true">↻</span>
          {{ loading ? '刷新中' : '刷新' }}
        </button>
      </div>
    </section>

    <div v-if="loading && !dashboard" class="loading panel" aria-live="polite">
      <!-- SpinKit chase：六个点追逐的纯 CSS 加载动画。 -->
      <div class="sk-chase" aria-hidden="true">
        <span v-for="i in 6" :key="i" class="sk-chase-dot"></span>
      </div>
      <p>正在向 Gin 接口要数据…</p>
    </div>

    <div v-else-if="error" class="panel error-panel" role="alert">
      <h2>数据没加载出来</h2>
      <p>{{ error }}</p>
      <p>确认后端已经启动：在项目根目录执行 <code>go run ./cmd/server</code>，然后点重试。</p>
      <button class="btn" type="button" @click="load">重试</button>
    </div>

    <template v-else-if="dashboard">
      <p class="meta rise">
        {{ dashboard.scene_label }} · {{ dashboard.month }}，对比 {{ dashboard.previous_month }} ·
        更新于 {{ dashboard.updated_at }}
        <span v-if="loading" class="meta-loading">正在刷新…</span>
      </p>

      <section class="kpi-grid rise" aria-label="关键指标">
        <KpiCard v-for="(kpi, index) in dashboard.kpis" :key="kpi.key" :kpi="kpi" :hero="index === 0" :index="index" :style="{ animationDelay: `${index * 70}ms` }" />
      </section>

      <div class="middle-grid rise">
        <TrendChart :trend="dashboard.trend" :label="dashboard.trend_label" />

        <section class="panel goal-panel">
          <div class="panel-head">
            <div>
              <h2>{{ dashboard.goal.label }}</h2>
              <p>{{ format(dashboard.goal.current) }} / {{ format(dashboard.goal.target) }} {{ dashboard.goal.unit }}</p>
            </div>
          </div>
          <div class="goal-ring-wrap">
            <svg class="goal-ring" viewBox="0 0 100 100" role="img" :aria-label="`${dashboard.goal.label} ${dashboard.goal.percent.toFixed(1)}%`">
              <defs>
                <linearGradient id="goal-gradient" x1="0%" y1="0%" x2="100%" y2="100%">
                  <stop offset="0%" stop-color="#5b5bd6" />
                  <stop offset="55%" stop-color="#00a6a6" />
                  <stop offset="100%" stop-color="#34d399" />
                </linearGradient>
              </defs>
              <circle cx="50" cy="50" r="42" class="ring-track" />
              <circle cx="50" cy="50" r="42" class="ring-value" :stroke-dasharray="goalDash" />
            </svg>
            <strong>{{ dashboard.goal.percent.toFixed(1) }}%</strong>
          </div>

          <h3 class="share-title">分类占比</h3>
          <div v-if="dashboard.categories.length" class="share-list">
            <div v-for="item in dashboard.categories" :key="item.name" class="share-row">
              <div class="share-meta">
                <span>{{ item.name }}</span>
                <span>{{ format(item.value) }} · {{ item.share_percent.toFixed(1) }}%</span>
              </div>
              <div class="share-bar"><span :style="{ width: `${Math.min(100, item.share_percent)}%` }"></span></div>
            </div>
          </div>
          <p v-else class="empty">这个月还没有分类数据，先去记一笔吧。</p>
        </section>
      </div>

      <section class="panel rise">
        <div class="panel-head detail-head">
          <div>
            <h2>明细</h2>
            <p>可以搜索、排序，点任意一行看详情弹窗，也可以导出 CSV。</p>
          </div>
          <div class="detail-tools">
            <input v-model="keyword" type="search" placeholder="搜索名称" aria-label="搜索明细" />
            <select v-model="sortBy" aria-label="排序方式">
              <option value="value">按数值排序</option>
              <option value="delta">按涨幅排序</option>
            </select>
            <a class="btn ghost" :href="dashboardCsvUrl(scene, month)">导出 CSV</a>
          </div>
        </div>

        <div class="table-wrap">
          <table>
            <thead>
              <tr><th>名称</th><th>数值</th><th>较上期</th><th>占比</th><th>状态</th><th>备注</th></tr>
            </thead>
            <tbody>
              <tr v-for="row in details" :key="row.name" class="clickable-row" tabindex="0" @click="selectedDetail = row" @keydown.enter="selectedDetail = row">
                <td>{{ row.name }}</td>
                <td>{{ format(row.value) }} {{ row.unit }}</td>
                <td :class="{ up: row.has_delta && row.delta_percent > 0, down: row.has_delta && row.delta_percent < 0 }">
                  {{ row.has_delta ? `${row.delta_percent > 0 ? '+' : ''}${row.delta_percent.toFixed(1)}%` : '暂无对比' }}
                </td>
                <td>{{ row.share_percent.toFixed(1) }}%</td>
                <td><span class="status">{{ row.status }}</span></td>
                <td>{{ row.note }}</td>
              </tr>
              <tr v-if="!details.length"><td colspan="6" class="empty">没有符合条件的数据。</td></tr>
            </tbody>
          </table>
        </div>
      </section>

      <section class="panel reuse rise">
        <div>
          <h2>套用到你的项目</h2>
          <p>
            前端只认 <code>kpis / trend / goal / categories / details</code> 这份结构。
            后端换成你的业务数据，或者新增一个 scene，页面不用改。
          </p>
        </div>
        <button class="btn" type="button" @click="copyApiConfig">
          {{ copied ? '✓ 已复制接口说明' : '复制接口说明' }}
        </button>
      </section>
    </template>

    <AppModal
      :open="Boolean(selectedDetail)"
      :title="selectedDetail?.name ?? ''"
      :subtitle="dashboard ? `${dashboard.scene_label} · ${dashboard.month}` : ''"
      @close="selectedDetail = null"
    >
      <div v-if="selectedDetail" class="detail-modal">
        <div class="drawer-amount">
          {{ format(selectedDetail.value) }} <span class="kpi-unit">{{ selectedDetail.unit }}</span>
        </div>
        <dl class="detail-list">
          <div><dt>较上期</dt><dd>{{ selectedDetail.has_delta ? `${selectedDetail.delta_percent > 0 ? '+' : ''}${selectedDetail.delta_percent.toFixed(1)}%` : '暂无对比' }}</dd></div>
          <div><dt>占比</dt><dd>{{ selectedDetail.share_percent.toFixed(1) }}%</dd></div>
          <div><dt>状态</dt><dd>{{ selectedDetail.status }}</dd></div>
          <div><dt>备注</dt><dd>{{ selectedDetail.note || '（无）' }}</dd></div>
        </dl>
        <div class="share-bar big">
          <span :style="{ width: `${Math.min(100, selectedDetail.share_percent)}%` }"></span>
        </div>
      </div>
      <template #footer>
        <button class="btn ghost" type="button" @click="selectedDetail = null">关闭</button>
        <a class="btn" :href="dashboardCsvUrl(scene, month)">导出当前场景 CSV</a>
      </template>
    </AppModal>
  </main>
</template>
