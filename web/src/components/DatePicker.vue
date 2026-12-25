<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { pad, today } from '../utils'

const props = withDefaults(
  defineProps<{ modelValue: string; placeholder?: string; clearable?: boolean }>(),
  { placeholder: '选择日期', clearable: false },
)
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()

const open = ref(false)
const trigger = ref<HTMLButtonElement | null>(null)
const popStyle = ref<Record<string, string>>({})
const viewYear = ref(2026)
const viewMonth = ref(1)

const weekdays = ['日', '一', '二', '三', '四', '五', '六']
const label = computed(() => {
  if (!props.modelValue) return props.placeholder
  const date = new Date(`${props.modelValue}T00:00:00`)
  return `${props.modelValue} 周${weekdays[date.getDay()]}`
})

const cells = computed(() => {
  const first = new Date(viewYear.value, viewMonth.value - 1, 1)
  const start = new Date(viewYear.value, viewMonth.value - 1, 1 - first.getDay())
  return Array.from({ length: 42 }, (_, index) => {
    const date = new Date(start)
    date.setDate(start.getDate() + index)
    const value = `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`
    return {
      value,
      day: date.getDate(),
      inMonth: date.getMonth() === viewMonth.value - 1,
      isToday: value === today(),
      selected: value === props.modelValue,
    }
  })
})

function syncView() {
  const base = props.modelValue || today()
  viewYear.value = Number(base.slice(0, 4))
  viewMonth.value = Number(base.slice(5, 7))
}

async function position() {
  await nextTick()
  const rect = trigger.value?.getBoundingClientRect()
  if (!rect) return
  const width = 300
  const height = 360
  const left = Math.min(Math.max(12, rect.left), window.innerWidth - width - 12)
  const top = rect.bottom + height + 12 <= window.innerHeight ? rect.bottom + 8 : Math.max(12, rect.top - height - 8)
  popStyle.value = { left: `${left}px`, top: `${top}px`, width: `${width}px` }
}

async function toggle() {
  open.value = !open.value
  if (open.value) {
    syncView()
    await position()
  }
}

function shiftMonth(delta: number) {
  const date = new Date(viewYear.value, viewMonth.value - 1 + delta, 1)
  viewYear.value = date.getFullYear()
  viewMonth.value = date.getMonth() + 1
}

function pick(value: string) {
  emit('update:modelValue', value)
  open.value = false
}

function onDocumentClick(event: MouseEvent) {
  const target = event.target as HTMLElement
  if (!target.closest('.date-picker-wrap') && !target.closest('.date-pop')) open.value = false
}

watch(open, (value) => {
  if (value) {
    document.addEventListener('mousedown', onDocumentClick)
    window.addEventListener('resize', position)
    window.addEventListener('scroll', position, true)
  } else {
    document.removeEventListener('mousedown', onDocumentClick)
    window.removeEventListener('resize', position)
    window.removeEventListener('scroll', position, true)
  }
})

onBeforeUnmount(() => {
  document.removeEventListener('mousedown', onDocumentClick)
  window.removeEventListener('resize', position)
  window.removeEventListener('scroll', position, true)
})
</script>

<template>
  <span class="date-picker-wrap">
    <button ref="trigger" class="date-trigger" type="button" :aria-expanded="open" @click="toggle">
      <span>{{ label }}</span>
      <span aria-hidden="true">▦</span>
    </button>
  </span>

  <!-- 传送到 body 并用 fixed 定位，任何卡片、弹窗、动画层都遮不住它。 -->
  <Teleport to="body">
    <Transition name="pop">
      <div v-if="open" class="date-pop" :style="popStyle" role="dialog" aria-label="选择日期">
        <div class="month-pop-head">
          <button class="icon-btn" type="button" aria-label="上个月" @click="shiftMonth(-1)">‹</button>
          <strong>{{ viewYear }}年{{ viewMonth }}月</strong>
          <button class="icon-btn" type="button" aria-label="下个月" @click="shiftMonth(1)">›</button>
        </div>
        <div class="calendar-weekdays">
          <span v-for="day in weekdays" :key="day">{{ day }}</span>
        </div>
        <div class="calendar-grid">
          <button
            v-for="cell in cells"
            :key="cell.value"
            type="button"
            :class="{ muted: !cell.inMonth, today: cell.isToday, selected: cell.selected }"
            @click="pick(cell.value)"
          >
            {{ cell.day }}
          </button>
        </div>
        <div class="date-pop-actions">
          <button v-if="clearable" class="btn ghost" type="button" @click="pick('')">清空</button>
          <button class="btn ghost" type="button" @click="pick(today())">今天</button>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>
