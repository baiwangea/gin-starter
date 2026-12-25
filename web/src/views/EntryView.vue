<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import EntryForm from '../components/EntryForm.vue'
import TransactionDrawer from '../components/TransactionDrawer.vue'
import TransactionRow from '../components/TransactionRow.vue'
import { fetchTransaction, fetchTransactions } from '../api'
import type { Transaction } from '../types'
import { bumpData, toast, ui } from '../ui'
import { currentMonth, isMonth, monthRange } from '../utils'

const route = useRoute()
const router = useRouter()
const editId = computed(() => {
  const id = Number(route.params.id)
  return Number.isInteger(id) && id > 0 ? id : 0
})
const editing = computed(() => editId.value > 0)
const month = computed(() => (isMonth(route.query.month) ? route.query.month : currentMonth()))

const initial = ref<Transaction | null>(null)
const recent = ref<Transaction[]>([])
const drawerItem = ref<Transaction | null>(null)
const loading = ref(true)
const error = ref('')

async function load() {
  loading.value = true
  error.value = ''
  try {
    initial.value = editing.value ? await fetchTransaction(editId.value) : null
    const range = monthRange(month.value)
    const data = await fetchTransactions({ ...range, page: 1, pageSize: 5 })
    recent.value = data.items
  } catch (err) {
    error.value = err instanceof Error ? err.message : '加载失败'
  } finally {
    loading.value = false
  }
}

function onSaved(item: Transaction, continueAdding: boolean) {
  bumpData()
  toast(editing.value ? '已保存修改' : '已记下')
  if (!continueAdding) {
    void router.push({ path: '/transactions', query: { month: item.occurred_on.slice(0, 7) } })
  }
}

watch(() => route.fullPath, load)
watch(() => ui.dataVersion, async () => {
  const range = monthRange(month.value)
  try {
    recent.value = (await fetchTransactions({ ...range, page: 1, pageSize: 5 })).items
  } catch {
    // 右侧最近列表刷新失败不打扰记账。
  }
})
onMounted(load)
</script>

<template>
  <main class="page">
    <section class="hero rise">
      <div>
        <p class="eyebrow">{{ editing ? '修改' : '新的一笔' }}</p>
        <h1>{{ editing ? '改这笔记账' : '记一笔' }}</h1>
        <p class="hero-sub">
          也可以在任何页面按 <kbd>N</kbd> 或点右下角 ＋，用弹窗快速记账，不用跳页。
        </p>
      </div>
    </section>

    <div v-if="loading" class="entry-layout" aria-label="加载中">
      <span class="skeleton-card tall"></span>
      <span class="skeleton-card tall"></span>
    </div>
    <div v-else-if="error" class="panel error-panel" role="alert">
      <h2>没加载出来</h2>
      <p>{{ error }}</p>
      <button class="btn" type="button" @click="load">重试</button>
    </div>

    <div v-else class="entry-layout rise">
      <section class="panel">
        <EntryForm
          :key="`${editId}-${initial?.updated_at ?? 'new'}`"
          :initial="initial"
          :month="month"
          @saved="onSaved"
          @cancel="router.push({ path: '/transactions', query: { month } })"
        />
      </section>

      <aside class="panel side-panel">
        <h2>记账小技巧</h2>
        <ul class="tips">
          <li>金额旁的「计算器」可以算 <code>36.5+12</code> 这种合单</li>
          <li>分类和备注都是点选，备注会按分类给常用词</li>
          <li>日期有今天、昨天、前天快捷按钮</li>
          <li>连续记账用「保存并再记一笔」，表单自动清空</li>
          <li>任何页面按 <kbd>⌘K</kbd> 打开命令面板，按 <kbd>N</kbd> 快速记账</li>
        </ul>

        <h2 class="side-title">本月最近</h2>
        <div v-if="recent.length" class="tx-list compact-list">
          <TransactionRow
            v-for="item in recent"
            :key="item.id"
            :item="item"
            :month="month"
            @select="drawerItem = $event"
          />
        </div>
        <p v-else class="empty">这个月还没有账，左边记下第一笔。</p>
      </aside>
    </div>

    <TransactionDrawer :item="drawerItem" @close="drawerItem = null" />
  </main>
</template>
