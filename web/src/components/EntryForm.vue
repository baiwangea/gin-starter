<script setup lang="ts">
import { computed, nextTick, onMounted, ref } from 'vue'
import DatePicker from './DatePicker.vue'
import { createTransaction, fetchCategories, updateTransaction } from '../api'
import type { Categories, Transaction } from '../types'
import { isMonth, pad, today } from '../utils'

const props = withDefaults(
  defineProps<{
    initial?: Transaction | null
    month?: string
    presetType?: 'expense' | 'income'
    showContinue?: boolean
  }>(),
  { initial: null, month: '', presetType: 'expense', showContinue: true },
)
const emit = defineEmits<{
  saved: [item: Transaction, continueAdding: boolean]
  cancel: []
}>()

const editing = computed(() => Boolean(props.initial))
const type = ref<'expense' | 'income'>(props.initial?.type ?? props.presetType)
const amount = ref(props.initial?.amount_yuan ?? '')
const category = ref(props.initial?.category ?? '')
const date = ref(props.initial?.occurred_on ?? defaultDate())
const note = ref(props.initial?.note ?? '')
const categories = ref<Categories>({ expense: [], income: [] })
const loading = ref(true)
const saving = ref(false)
const saved = ref(false)
const error = ref('')
const amountInput = ref<HTMLInputElement | null>(null)
const calcOpen = ref(false)
const calcExpression = ref('')

const categoryOptions = computed(() => categories.value[type.value])
const quickAmounts = ['10', '20', '50', '100', '200', '500']
const noteSuggestions = computed(() => {
  const map: Record<string, string[]> = {
    餐饮: ['早餐', '午餐', '晚餐', '咖啡', '外卖'],
    交通: ['地铁', '打车', '公交', '加油'],
    购物: ['日用品', '衣服', '数码'],
    住房: ['房租', '水电', '物业'],
    娱乐: ['电影', '游戏', '聚会'],
    医疗: ['挂号', '药', '检查'],
    工资: ['月薪'],
    奖金: ['绩效', '年终奖'],
  }
  return map[category.value] ?? []
})

function defaultDate(): string {
  const now = today()
  return isMonth(props.month) && !now.startsWith(props.month) ? `${props.month}-01` : now
}

function offsetDate(days: number): string {
  const value = new Date()
  value.setDate(value.getDate() + days)
  return `${value.getFullYear()}-${pad(value.getMonth() + 1)}-${pad(value.getDate())}`
}

function pickType(next: 'expense' | 'income') {
  type.value = next
  if (!categoryOptions.value.includes(category.value)) {
    category.value = categoryOptions.value[0] ?? ''
  }
}

// 金额计算器：只支持数字和 + - * / ( )，自己解析，不用 eval。
function evaluate(expression: string): number {
  const tokens = expression.replace(/\s+/g, '').match(/(\d+(?:\.\d+)?|[+\-*/()])/g)
  if (!tokens || tokens.join('') !== expression.replace(/\s+/g, '')) throw new Error('算式不对')
  let pos = 0
  const peek = () => tokens[pos]
  const next = () => tokens[pos++]
  function parseExpr(): number {
    let value = parseTerm()
    while (peek() === '+' || peek() === '-') {
      const op = next()
      const right = parseTerm()
      value = op === '+' ? value + right : value - right
    }
    return value
  }
  function parseTerm(): number {
    let value = parseFactor()
    while (peek() === '*' || peek() === '/') {
      const op = next()
      const right = parseFactor()
      if (op === '/' && right === 0) throw new Error('不能除以 0')
      value = op === '*' ? value * right : value / right
    }
    return value
  }
  function parseFactor(): number {
    const token = next()
    if (token === '(') {
      const value = parseExpr()
      if (next() !== ')') throw new Error('括号不对')
      return value
    }
    if (token === '-') return -parseFactor()
    const value = Number(token)
    if (!Number.isFinite(value)) throw new Error('算式不对')
    return value
  }
  const result = parseExpr()
  if (pos !== tokens.length || !Number.isFinite(result)) throw new Error('算式不对')
  return result
}

function applyCalc() {
  try {
    const value = evaluate(calcExpression.value)
    if (value <= 0) throw new Error('金额要大于 0')
    amount.value = value.toFixed(2).replace(/\.?0+$/, '')
    calcOpen.value = false
    error.value = ''
  } catch (err) {
    error.value = err instanceof Error ? err.message : '算式不对'
  }
}

async function init() {
  try {
    categories.value = await fetchCategories()
    if (!category.value) category.value = categoryOptions.value[0] ?? ''
  } catch (err) {
    error.value = err instanceof Error ? err.message : '分类加载失败'
  } finally {
    loading.value = false
    await nextTick()
    amountInput.value?.focus({ preventScroll: true })
    amountInput.value?.select()
  }
}

async function save(continueAdding = false) {
  error.value = ''
  if (!amount.value.trim()) {
    error.value = '请填写金额'
    amountInput.value?.focus({ preventScroll: true })
    return
  }
  saving.value = true
  try {
    const payload = {
      type: type.value,
      amount_yuan: amount.value.trim(),
      category: category.value,
      note: note.value.trim(),
      occurred_on: date.value,
    }
    const item = props.initial
      ? await updateTransaction(props.initial.id, payload)
      : await createTransaction(payload)
    saved.value = true
    await new Promise((resolve) => setTimeout(resolve, 380))
    emit('saved', item, continueAdding)
    if (continueAdding && !editing.value) {
      amount.value = ''
      note.value = ''
      saved.value = false
      saving.value = false
      amountInput.value?.focus({ preventScroll: true })
    }
  } catch (err) {
    error.value = err instanceof Error ? err.message : '保存失败'
    saved.value = false
  } finally {
    saving.value = false
  }
}

onMounted(init)
</script>

<template>
  <form class="entry-form compact" @submit.prevent="save(false)">
    <div class="segmented type-switch" role="group" aria-label="类型">
      <button type="button" :class="{ active: type === 'expense' }" @click="pickType('expense')">支出</button>
      <button type="button" :class="{ active: type === 'income' }" @click="pickType('income')">收入</button>
    </div>

    <label class="field amount-field">
      <span>金额（元）</span>
      <span class="amount-wrap">
        <input
          ref="amountInput"
          v-model="amount"
          inputmode="decimal"
          placeholder="12.50"
          autocomplete="off"
          required
        />
        <button class="calc-btn" type="button" title="金额计算器" @click="calcOpen = !calcOpen">计算器</button>
      </span>
    </label>

    <div v-if="calcOpen" class="calc-pop">
      <input
        v-model="calcExpression"
        placeholder="例如：36.5+12+8"
        autocomplete="off"
        @keydown.enter.prevent="applyCalc"
      />
      <button class="btn" type="button" @click="applyCalc">算好填入</button>
      <span>支持 + − × ÷ 和括号，回车确认</span>
    </div>

    <div class="chip-row" aria-label="快捷金额">
      <button v-for="value in quickAmounts" :key="value" type="button" class="chip" @click="amount = value">
        ¥{{ value }}
      </button>
    </div>

    <fieldset class="field">
      <legend>分类</legend>
      <div v-if="loading" class="chip-row">
        <span v-for="i in 6" :key="i" class="skeleton-chip"></span>
      </div>
      <div v-else class="chip-row">
        <button
          v-for="name in categoryOptions"
          :key="name"
          type="button"
          class="chip category-chip"
          :class="{ active: category === name }"
          @click="category = name"
        >
          {{ name }}
        </button>
      </div>
    </fieldset>

    <div class="form-grid">
      <label class="field">
        <span>日期</span>
        <DatePicker v-model="date" />
        <span class="chip-row mini">
          <button type="button" class="chip small" :class="{ active: date === today() }" @click="date = today()">今天</button>
          <button type="button" class="chip small" :class="{ active: date === offsetDate(-1) }" @click="date = offsetDate(-1)">昨天</button>
          <button type="button" class="chip small" :class="{ active: date === offsetDate(-2) }" @click="date = offsetDate(-2)">前天</button>
        </span>
      </label>
      <label class="field">
        <span>备注</span>
        <input v-model="note" maxlength="200" placeholder="例如：午餐" autocomplete="off" />
        <span v-if="noteSuggestions.length" class="chip-row mini">
          <button
            v-for="text in noteSuggestions"
            :key="text"
            type="button"
            class="chip small"
            :class="{ active: note === text }"
            @click="note = text"
          >
            {{ text }}
          </button>
        </span>
      </label>
    </div>

    <p v-if="error" class="error-banner" role="alert">{{ error }}</p>

    <div class="actions">
      <button class="btn save-btn" type="submit" :disabled="saving">
        {{ saved ? '✓ 已记下' : saving ? '保存中…' : editing ? '保存修改' : '记下' }}
      </button>
      <button
        v-if="showContinue && !editing"
        class="btn ghost"
        type="button"
        :disabled="saving"
        @click="save(true)"
      >
        保存并再记一笔
      </button>
      <button class="btn ghost" type="button" @click="emit('cancel')">取消</button>
    </div>
  </form>
</template>
