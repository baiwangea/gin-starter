<script setup lang="ts">
import { computed } from 'vue'
import type { CategorySum } from '../types'
import { formatCents } from '../utils'

const props = defineProps<{ rows: CategorySum[]; showCount?: boolean }>()

const max = computed(() => Math.max(0, ...props.rows.map((row) => row.total_cents)))
const total = computed(() => props.rows.reduce((sum, row) => sum + row.total_cents, 0))

function width(row: CategorySum): string {
  return `${max.value ? Math.max(4, (row.total_cents / max.value) * 100) : 0}%`
}

function share(row: CategorySum): string {
  return total.value ? `${((row.total_cents / total.value) * 100).toFixed(1)}%` : '0%'
}
</script>

<template>
  <div class="category-bars">
    <div v-for="row in rows" :key="`${row.type}-${row.category}`" class="category-row">
      <div class="category-meta">
        <span><i class="dot" :class="row.type"></i>{{ row.category }}</span>
        <span>
          {{ formatCents(row.total_cents) }} · {{ share(row) }}
          <template v-if="showCount">· {{ row.count }} 笔</template>
        </span>
      </div>
      <div class="share-bar">
        <span :class="{ income: row.type === 'income' }" :style="{ width: width(row) }"></span>
      </div>
    </div>
  </div>
</template>
