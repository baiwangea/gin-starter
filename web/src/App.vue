<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import GlobalOverlays from './components/GlobalOverlays.vue'
import { openQuickAdd, ui } from './ui'
import { currentMonth, isMonth } from './utils'

const route = useRoute()
const month = computed(() => (isMonth(route.query.month) ? route.query.month : currentMonth()))

const nav = [
  { label: '概览', icon: '⌂', path: '/', names: ['overview'] },
  { label: '明细', icon: '☰', path: '/transactions', names: ['transactions', 'entry-edit'] },
  { label: '月报', icon: '◔', path: '/summary', names: ['summary'] },
  { label: '汇总', icon: '▦', path: '/dashboard', names: ['dashboard'] },
]

function isActive(names: string[]): boolean {
  return names.includes(String(route.name))
}

// 主题：自动 / 浅色 / 深色，记在浏览器里，下次打开还是这个选择。
type Theme = 'auto' | 'light' | 'dark'
const theme = ref<Theme>((localStorage.getItem('ledger-theme') as Theme) || 'auto')
const themeLabel = computed(() => ({ auto: '自动', light: '浅色', dark: '深色' })[theme.value])

function applyTheme() {
  if (theme.value === 'auto') document.documentElement.removeAttribute('data-theme')
  else document.documentElement.dataset.theme = theme.value
  localStorage.setItem('ledger-theme', theme.value)
}

function cycleTheme() {
  theme.value = theme.value === 'auto' ? 'light' : theme.value === 'light' ? 'dark' : 'auto'
  applyTheme()
}

function isTyping(target: EventTarget | null): boolean {
  const element = target as HTMLElement | null
  return Boolean(element && ['INPUT', 'TEXTAREA', 'SELECT'].includes(element.tagName))
}

function onShortcut(event: KeyboardEvent) {
  if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'k') {
    event.preventDefault()
    ui.commandOpen = true
    return
  }
  if (isTyping(event.target) || ui.quickAddOpen || ui.commandOpen) return
  if (event.key.toLowerCase() === 'n') {
    event.preventDefault()
    openQuickAdd()
  } else if (event.key === '?') {
    event.preventDefault()
    ui.shortcutOpen = true
  }
}

onMounted(() => {
  applyTheme()
  window.addEventListener('keydown', onShortcut)
})
onBeforeUnmount(() => window.removeEventListener('keydown', onShortcut))
</script>

<template>
  <header class="top">
    <div class="top-inner">
      <RouterLink class="mark" :to="{ path: '/', query: { month } }">
        <span class="mark-badge" aria-hidden="true">¥</span>
        口袋记账
      </RouterLink>
      <nav class="nav" aria-label="主导航">
        <RouterLink
          v-for="item in nav"
          :key="item.path"
          :to="{ path: item.path, query: { month } }"
          :aria-current="isActive(item.names) ? 'page' : undefined"
        >
          {{ item.label }}
        </RouterLink>
      </nav>
      <button class="search-btn" type="button" @click="ui.commandOpen = true">
        <span>搜索动作…</span>
        <kbd>⌘K</kbd>
      </button>
      <button class="icon-btn theme-btn" type="button" :title="`主题：${themeLabel}，点击切换`" @click="cycleTheme">
        {{ theme === 'dark' ? '☾' : theme === 'light' ? '☀' : '◐' }}
      </button>
      <button class="btn add-btn" type="button" @click="openQuickAdd()">＋ 记一笔</button>
    </div>
  </header>

  <RouterView v-slot="{ Component }">
    <Transition name="page" mode="out-in">
      <component :is="Component" :key="route.path" />
    </Transition>
  </RouterView>

  <footer class="footer">
    <span>口袋记账 · 数据存在本机 SQLite</span>
    <button class="text-link" type="button" @click="ui.shortcutOpen = true">快捷键 ?</button>
    <span>Vue 前端 · Go + Gin 后端</span>
  </footer>

  <!-- 悬浮记账按钮：任何位置一键开弹窗 -->
  <button class="fab" type="button" aria-label="快速记一笔" title="快速记一笔（N）" @click="openQuickAdd()">
    ＋
  </button>

  <!-- 手机底部导航：拇指够得着 -->
  <nav class="bottom-nav" aria-label="手机导航">
    <RouterLink
      v-for="item in nav"
      :key="item.path"
      :to="{ path: item.path, query: { month } }"
      :aria-current="isActive(item.names) ? 'page' : undefined"
    >
      <span aria-hidden="true">{{ item.icon }}</span>
      {{ item.label }}
    </RouterLink>
    <button type="button" @click="openQuickAdd()">
      <span aria-hidden="true">＋</span>
      记账
    </button>
  </nav>

  <GlobalOverlays />
</template>
