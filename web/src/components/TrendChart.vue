<script setup lang="ts">
import { computed, ref } from 'vue'
import type { DashboardTrend } from '../types'

const props = defineProps<{ trend: DashboardTrend[]; label: string }>()

const hover = ref<number | null>(null)
const width = 720
const height = 240
const padding = 28

const maxValue = computed(() => {
  const max = Math.max(0, ...props.trend.flatMap((point) => [point.current, point.previous]))
  return max || 1
})

function x(index: number): number {
  if (props.trend.length < 2) return padding
  return padding + (index / (props.trend.length - 1)) * (width - padding * 2)
}

function y(value: number): number {
  return height - padding - (value / maxValue.value) * (height - padding * 2)
}

function line(key: 'current' | 'previous'): string {
  return props.trend.map((point, index) => `${x(index).toFixed(1)},${y(point[key]).toFixed(1)}`).join(' ')
}

const area = computed(() => {
  if (!props.trend.length) return ''
  const top = props.trend.map((point, index) => `${x(index).toFixed(1)},${y(point.current).toFixed(1)}`).join(' ')
  return `${padding},${height - padding} ${top} ${width - padding},${height - padding}`
})

const hoverPoint = computed(() => (hover.value === null ? null : props.trend[hover.value]))

function format(value: number): string {
  return value.toLocaleString('zh-CN', { maximumFractionDigits: 2 })
}
</script>

<template>
  <section class="panel trend-panel">
    <div class="panel-head">
      <div>
        <h2>{{ label }}</h2>
        <p>实线是本月，虚线是上月同一天。把鼠标放上去看单日数值。</p>
      </div>
      <div class="legend"><span class="legend-current">本月</span><span class="legend-previous">上月</span></div>
    </div>

    <div class="chart-wrap">
      <svg class="trend-chart" :viewBox="`0 0 ${width} ${height}`" role="img" :aria-label="label" @mouseleave="hover = null">
        <defs>
          <linearGradient id="trend-area-gradient" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stop-color="#5b5bd6" stop-opacity="0.34" />
            <stop offset="60%" stop-color="#00a6a6" stop-opacity="0.13" />
            <stop offset="100%" stop-color="#00a6a6" stop-opacity="0" />
          </linearGradient>
          <linearGradient id="trend-line-gradient" x1="0" y1="0" x2="1" y2="0">
            <stop offset="0%" stop-color="#5b5bd6" />
            <stop offset="55%" stop-color="#7c6cf0" />
            <stop offset="100%" stop-color="#00b8a9" />
          </linearGradient>
        </defs>
        <g class="chart-grid">
          <line v-for="ratio in [0, 0.25, 0.5, 0.75, 1]" :key="ratio" :x1="padding" :x2="width - padding" :y1="padding + ratio * (height - padding * 2)" :y2="padding + ratio * (height - padding * 2)" />
        </g>
        <polygon :points="area" class="chart-area" fill="url(#trend-area-gradient)" />
        <polyline :points="line('previous')" class="chart-line previous" fill="none" />
        <polyline :points="line('current')" class="chart-line current" fill="none" stroke="url(#trend-line-gradient)" pathLength="100" />
        <line v-if="hover !== null" :x1="x(hover)" :x2="x(hover)" :y1="padding" :y2="height - padding" class="chart-guide" />
        <g v-for="(point, index) in trend" :key="point.date">
          <circle
            :cx="x(index)"
            :cy="y(point.current)"
            r="14"
            class="chart-hit"
            @mouseenter="hover = index"
          />
          <circle v-if="hover === index" :cx="x(index)" :cy="y(point.current)" r="4.5" class="chart-dot" />
          <text v-if="index % 5 === 0 || index === trend.length - 1" :x="x(index)" :y="height - 6" text-anchor="middle" class="chart-axis">
            {{ point.label }}
          </text>
        </g>
      </svg>
      <div v-if="hoverPoint && hover !== null" class="chart-tooltip" :style="{ left: `${(x(hover) / width) * 100}%` }">
        <strong>{{ hoverPoint.date }}</strong>
        <span>本月 {{ format(hoverPoint.current) }}</span>
        <span>上月 {{ format(hoverPoint.previous) }}</span>
      </div>
    </div>
  </section>
</template>
