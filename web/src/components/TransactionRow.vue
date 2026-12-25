<script setup lang="ts">
import type { Transaction } from '../types'
import { formatCents } from '../utils'

defineProps<{ item: Transaction; month: string }>()
</script>

<template>
  <div class="tx-row">
    <div class="tx-date">
      <strong>{{ item.occurred_on.slice(8) }}日</strong>
      <span>{{ item.occurred_on.slice(0, 7) }}</span>
    </div>
    <div class="tx-main">
      <div class="tx-title">
        <span class="tag" :class="item.type === 'income' ? 'in' : 'out'">{{ item.type_label }}</span>
        <strong>{{ item.category }}</strong>
        <span v-if="item.note" class="tx-note">{{ item.note }}</span>
      </div>
    </div>
    <div class="tx-amount" :class="item.type === 'income' ? 'pos' : 'neg'">
      {{ item.type === 'income' ? '+' : '−' }}{{ formatCents(item.amount_cents) }}
    </div>
    <div class="tx-ops">
      <RouterLink class="text-link" :to="{ path: `/transactions/${item.id}/edit`, query: { month } }">修改</RouterLink>
      <slot name="actions" :item="item" />
    </div>
  </div>
</template>
