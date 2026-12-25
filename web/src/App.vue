<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { currentMonth, isMonth } from './utils'

const route = useRoute()
const month = computed(() => (isMonth(route.query.month) ? route.query.month : currentMonth()))

const nav = [
  { label: '概览', path: '/', names: ['overview'] },
  { label: '明细', path: '/transactions', names: ['transactions', 'entry-edit'] },
  { label: '月报', path: '/summary', names: ['summary'] },
  { label: '汇总', path: '/dashboard', names: ['dashboard'] },
]

function isActive(names: string[]): boolean {
  return names.includes(String(route.name))
}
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
      <RouterLink class="btn add-btn" :to="{ path: '/transactions/new', query: { month } }">
        ＋ 记一笔
      </RouterLink>
    </div>
  </header>

  <RouterView v-slot="{ Component }">
    <Transition name="page" mode="out-in">
      <component :is="Component" :key="route.path" />
    </Transition>
  </RouterView>

  <footer class="footer">
    <span>口袋记账 · 数据存在本机 SQLite</span>
    <span>Vue 前端 · Go + Gin 后端</span>
  </footer>
</template>
