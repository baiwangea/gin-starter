<script setup lang="ts">
import { computed } from 'vue'
import type { CategorySum } from '../types'
import { formatCents } from '../utils'

const props = defineProps<{ rows: CategorySum[]; showCount?: boolean }>()
const emit = defineEmits<{ select: [row: CategorySum] }>()

const max = computed(() => Math.max(0, ...props.rows.map((row) => row.total_cents)))
const totalsByType = computed(() => ({
  expense: props.rows.filter((row) => row.type === 'expense').reduce((sum, row) => sum + row.total_cents, 0),
  income: props.rows.filter((row) => row.type === 'income').reduce((sum, row) => sum + row.total_cents, 0),
}))

function width(row: CategorySum): string {
  return `${max.value ? Math.max(4, (row.total_cents / max.value) * 100) : 0}%`
}

function share(row: CategorySum): string {
  const total = totalsByType.value[row.type]
  return total ? `${((row.total_cents / total) * 100).toFixed(1)}%` : '0%'
}
</script>

<template>
  <div class="category-bars">
    <button v-for="row in rows" :key="`${row.type}-${row.category}`" type="button" class="category-row clickable" :aria-label="`查看${row.category}明细`" @click="emit('select', row)">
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
    </button>
  </div>
</template>
