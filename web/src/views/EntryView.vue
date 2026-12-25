<script setup lang="ts">
import { computed, nextTick, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import LoadingState from '../components/LoadingState.vue'
import { createTransaction, fetchCategories, fetchTransaction, updateTransaction } from '../api'
import type { Categories } from '../types'
import { isMonth, today } from '../utils'

const route = useRoute()
const router = useRouter()
const editId = computed(() => {
  const id = Number(route.params.id)
  return Number.isInteger(id) && id > 0 ? id : 0
})
const editing = computed(() => editId.value > 0)

const type = ref<'expense' | 'income'>('expense')
const amount = ref('')
const category = ref('')
const date = ref(today())
const note = ref('')
const categories = ref<Categories>({ expense: [], income: [] })
const loading = ref(true)
const saving = ref(false)
const saved = ref(false)
const error = ref('')
const amountInput = ref<HTMLInputElement | null>(null)

const categoryOptions = computed(() => categories.value[type.value])
const quickAmounts = ['10', '20', '50', '100', '200', '500']

function pickType(next: 'expense' | 'income') {
  type.value = next
  if (!categoryOptions.value.includes(category.value)) {
    category.value = categoryOptions.value[0] ?? ''
  }
}

function defaultDate(): string {
  const month = isMonth(route.query.month) ? route.query.month : ''
  const now = today()
  return month && !now.startsWith(month) ? `${month}-01` : now
}

async function init() {
  loading.value = true
  error.value = ''
  try {
    categories.value = await fetchCategories()
    category.value = categoryOptions.value[0] ?? ''
    date.value = defaultDate()
    if (editing.value) {
      const item = await fetchTransaction(editId.value)
      type.value = item.type
      amount.value = item.amount_yuan
      category.value = item.category
      date.value = item.occurred_on
      note.value = item.note
    }
  } catch (err) {
    error.value = err instanceof Error ? err.message : '加载失败'
  } finally {
    loading.value = false
    await nextTick()
    amountInput.value?.focus()
  }
}

async function save(continueAdding = false) {
  error.value = ''
  if (!amount.value.trim()) {
    error.value = '请填写金额'
    amountInput.value?.focus()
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
    if (editing.value) await updateTransaction(editId.value, payload)
    else await createTransaction(payload)

    saved.value = true
    await new Promise((resolve) => setTimeout(resolve, 450))
    if (continueAdding && !editing.value) {
      amount.value = ''
      note.value = ''
      saved.value = false
      saving.value = false
      amountInput.value?.focus()
      return
    }
    await router.push({ path: '/transactions', query: { month: date.value.slice(0, 7) } })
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
  <main class="page narrow-page">
    <section class="hero rise">
      <div>
        <p class="eyebrow">{{ editing ? '修改' : '新的一笔' }}</p>
        <h1>{{ editing ? '改这笔记账' : '记一笔' }}</h1>
        <p class="hero-sub">选类型、点分类、填金额，三步记完。金额最多两位小数，备注可以留空。</p>
      </div>
    </section>

    <LoadingState v-if="loading" text="正在准备表单…" />

    <form v-else class="panel entry-form rise" @submit.prevent="save(false)">
      <div class="segmented type-switch" role="group" aria-label="类型">
        <button type="button" :class="{ active: type === 'expense' }" @click="pickType('expense')">支出</button>
        <button type="button" :class="{ active: type === 'income' }" @click="pickType('income')">收入</button>
      </div>

      <label class="field amount-field">
        <span>金额（元）</span>
        <input
          ref="amountInput"
          v-model="amount"
          inputmode="decimal"
          placeholder="12.50"
          autocomplete="off"
          required
        />
      </label>
      <div class="chip-row" aria-label="快捷金额">
        <button v-for="value in quickAmounts" :key="value" type="button" class="chip" @click="amount = value">
          ¥{{ value }}
        </button>
      </div>

      <fieldset class="field">
        <legend>分类</legend>
        <div class="chip-row">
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
          <input v-model="date" type="date" required />
        </label>
        <label class="field">
          <span>备注</span>
          <input v-model="note" maxlength="200" placeholder="例如：午餐" autocomplete="off" />
        </label>
      </div>

      <p v-if="error" class="error-banner" role="alert">{{ error }}</p>

      <div class="actions">
        <button class="btn save-btn" type="submit" :disabled="saving">
          {{ saved ? '✓ 已记下' : saving ? '保存中…' : editing ? '保存修改' : '记下' }}
        </button>
        <button v-if="!editing" class="btn ghost" type="button" :disabled="saving" @click="save(true)">
          保存并再记一笔
        </button>
        <RouterLink class="btn ghost" :to="{ path: '/transactions', query: { month: date.slice(0, 7) } }">返回明细</RouterLink>
      </div>
    </form>
  </main>
</template>
