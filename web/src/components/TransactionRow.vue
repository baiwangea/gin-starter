<script setup lang="ts">
import type { Transaction } from '../types'
import { formatCents } from '../utils'

withDefaults(
  defineProps<{ item: Transaction; month: string; selectable?: boolean; selected?: boolean }>(),
  { selectable: false, selected: false },
)
const emit = defineEmits<{
  select: [item: Transaction]
  toggle: [item: Transaction, checked: boolean]
}>()
</script>

<template>
  <div
    class="tx-row clickable"
    :class="{ 'has-check': selectable, selected }"
    role="button"
    tabindex="0"
    :aria-label="`查看 ${item.category} ${formatCents(item.amount_cents)} 元详情`"
    @click="emit('select', item)"
    @keydown.enter="emit('select', item)"
  >
    <label v-if="selectable" class="tx-check" @click.stop>
      <input
        type="checkbox"
        :checked="selected"
        :aria-label="`选择 ${item.category}`"
        @change="emit('toggle', item, ($event.target as HTMLInputElement).checked)"
      />
    </label>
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
    <div class="tx-ops" @click.stop>
      <slot name="actions" :item="item">
        <span class="tx-chevron" aria-hidden="true">›</span>
      </slot>
    </div>
  </div>
</template>
