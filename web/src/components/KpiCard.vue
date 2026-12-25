<script setup lang="ts">
import { computed } from 'vue'
import NumberFlow from '@number-flow/vue'
import type { DashboardKpi } from '../types'

const props = withDefaults(defineProps<{ kpi: DashboardKpi; hero?: boolean; index?: number }>(), { hero: false, index: 0 })

// 迷你趋势线：把 sparkline 的数字换算成 SVG 折线坐标。
const points = computed(() => {
  const values = props.kpi.sparkline
  if (values.length < 2) return ''
  const max = Math.max(...values)
  const min = Math.min(...values)
  const range = max - min || 1
  return values
    .map((value, index) => {
      const x = (index / (values.length - 1)) * 100
      const y = 26 - ((value - min) / range) * 22
      return `${x.toFixed(1)},${y.toFixed(1)}`
    })
    .join(' ')
})

const areaPoints = computed(() => (points.value ? `0,30 ${points.value} 100,30` : ''))

const deltaText = computed(() => {
  if (!props.kpi.has_delta) return '暂无上期对比'
  // 上期基数太小时百分比会大得没意义，封顶显示，避免徽章被撑爆。
  if (Math.abs(props.kpi.delta_percent) > 999) return props.kpi.delta_percent > 0 ? '大幅增长' : '大幅下降'
  const sign = props.kpi.delta_percent > 0 ? '+' : ''
  return `${sign}${props.kpi.delta_percent.toFixed(1)}% 较上期`
})

const numberFormat = computed(() => {
  if (props.kpi.format === 'currency') {
    return { minimumFractionDigits: 2, maximumFractionDigits: 2 }
  }
  if (props.kpi.format === 'percent') {
    return { minimumFractionDigits: 1, maximumFractionDigits: 1 }
  }
  return { maximumFractionDigits: 0 }
})
</script>

<template>
  <article class="kpi-card" :class="[`kpi-tone-${index % 4}`, { 'kpi-hero': hero }]">
    <div class="kpi-top">
      <span class="kpi-label"><i class="kpi-dot" aria-hidden="true"></i>{{ kpi.label }}</span>
      <span
        class="delta"
        :class="{ up: kpi.has_delta && kpi.delta_percent > 0, down: kpi.has_delta && kpi.delta_percent < 0 }"
      >
        {{ deltaText }}
      </span>
    </div>
    <div class="kpi-value">
      <!-- number-flow：数字变化时每一位像计数器一样滚动，而不是硬跳。 -->
      <NumberFlow :value="kpi.value" :format="numberFormat" />
      <span class="kpi-unit">{{ kpi.unit }}</span>
    </div>
    <svg class="sparkline" viewBox="0 0 100 30" preserveAspectRatio="none" aria-hidden="true">
      <polygon :points="areaPoints" class="spark-area" />
      <polyline :points="points" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round" stroke-linecap="round" />
    </svg>
  </article>
</template>
