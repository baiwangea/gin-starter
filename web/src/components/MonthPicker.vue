<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { currentMonth, monthLabel, pad } from '../utils'

const props = defineProps<{ modelValue: string }>()
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()

const open = ref(false)
const viewYear = ref(Number(props.modelValue.slice(0, 4)))
const root = ref<HTMLElement | null>(null)
const popStyle = ref<Record<string, string>>({})

const selectedYear = computed(() => Number(props.modelValue.slice(0, 4)))
const selectedMonth = computed(() => Number(props.modelValue.slice(5, 7)))

function shift(delta: number) {
  const [year, month] = props.modelValue.split('-').map(Number)
  const date = new Date(year, month - 1 + delta, 1)
  emit('update:modelValue', `${date.getFullYear()}-${pad(date.getMonth() + 1)}`)
}

function pick(month: number) {
  emit('update:modelValue', `${viewYear.value}-${pad(month)}`)
  open.value = false
}

async function position() {
  await nextTick()
  const rect = root.value?.getBoundingClientRect()
  if (!rect) return
  const width = 272
  const height = 300
  const left = Math.min(Math.max(12, rect.right - width), window.innerWidth - width - 12)
  const top = rect.bottom + height + 12 <= window.innerHeight ? rect.bottom + 8 : Math.max(12, rect.top - height - 8)
  popStyle.value = { left: `${left}px`, top: `${top}px`, width: `${width}px` }
}

async function toggle() {
  viewYear.value = selectedYear.value
  open.value = !open.value
  if (open.value) await position()
}

watch(open, (value) => {
  if (value) {
    window.addEventListener('resize', position)
    window.addEventListener('scroll', position, true)
  } else {
    window.removeEventListener('resize', position)
    window.removeEventListener('scroll', position, true)
  }
})

function onDocumentClick(event: MouseEvent) {
  const target = event.target as HTMLElement
  if (root.value && !root.value.contains(target) && !target.closest('.month-pop')) open.value = false
}

document.addEventListener('mousedown', onDocumentClick)
onBeforeUnmount(() => {
  document.removeEventListener('mousedown', onDocumentClick)
  window.removeEventListener('resize', position)
  window.removeEventListener('scroll', position, true)
})
</script>

<template>
  <div ref="root" class="month-picker-wrap">
    <button class="month-step" type="button" aria-label="上个月" @click="shift(-1)">‹</button>
    <button class="month-current" type="button" :aria-expanded="open" @click="toggle">
      {{ monthLabel(modelValue) }}
      <span aria-hidden="true">▾</span>
    </button>
    <button class="month-step" type="button" aria-label="下个月" @click="shift(1)">›</button>

    <Teleport to="body">
    <Transition name="pop">
      <div v-if="open" class="month-pop fixed-pop" :style="popStyle" role="dialog" aria-label="选择月份">
        <div class="month-pop-head">
          <button class="icon-btn" type="button" aria-label="上一年" @click="viewYear--">‹</button>
          <strong>{{ viewYear }}年</strong>
          <button class="icon-btn" type="button" aria-label="下一年" @click="viewYear++">›</button>
        </div>
        <div class="month-grid">
          <button
            v-for="month in 12"
            :key="month"
            type="button"
            :class="{ active: viewYear === selectedYear && month === selectedMonth }"
            @click="pick(month)"
          >
            {{ month }}月
          </button>
        </div>
        <button
          class="btn ghost month-today"
          type="button"
          @click="emit('update:modelValue', currentMonth()); open = false"
        >
          回到本月
        </button>
      </div>
    </Transition>
    </Teleport>
  </div>
</template>
