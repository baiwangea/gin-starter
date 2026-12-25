<script setup lang="ts">
import { ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import AppModal from './AppModal.vue'
import TransactionRow from './TransactionRow.vue'
import { fetchTransactions } from '../api'
import type { CategorySum, Transaction } from '../types'
import { formatCents, monthLabel, monthRange } from '../utils'

const props = defineProps<{ row: CategorySum | null; month: string }>()
const emit = defineEmits<{ close: []; select: [item: Transaction] }>()
const router = useRouter()

const items = ref<Transaction[]>([])
const loading = ref(false)
const error = ref('')

watch(
  () => props.row,
  async (row) => {
    if (!row) return
    loading.value = true
    error.value = ''
    try {
      const data = await fetchTransactions({
        ...monthRange(props.month),
        page: 1,
        pageSize: 50,
        type: row.type,
        category: row.category,
      })
      items.value = data.items
    } catch (err) {
      error.value = err instanceof Error ? err.message : '加载失败'
    } finally {
      loading.value = false
    }
  },
)

function goTransactions() {
  if (!props.row) return
  emit('close')
  void router.push({
    path: '/transactions',
    query: { month: props.month, type: props.row.type, category: props.row.category },
  })
}
</script>

<template>
  <AppModal
    :open="Boolean(row)"
    :title="row ? `${row.category} · ${monthLabel(month)}` : ''"
    :subtitle="row ? `${row.type_label}共 ${formatCents(row.total_cents)} 元 · ${row.count} 笔，点任意一笔看详情` : ''"
    wide
    @close="emit('close')"
  >
    <div v-if="loading" class="skeleton-list" aria-label="加载中">
      <span v-for="i in 5" :key="i" class="skeleton-row"></span>
    </div>
    <p v-else-if="error" class="error-banner">{{ error }}</p>
    <div v-else-if="items.length" class="tx-list">
      <TransactionRow
        v-for="item in items"
        :key="item.id"
        :item="item"
        :month="month"
        @select="emit('select', $event)"
      />
    </div>
    <p v-else class="empty">这个分类本月没有账。</p>

    <template #footer>
      <button class="btn ghost" type="button" @click="emit('close')">关闭</button>
      <button class="btn" type="button" @click="goTransactions">在明细里筛选查看</button>
    </template>
  </AppModal>
</template>
