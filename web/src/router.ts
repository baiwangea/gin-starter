import { createRouter, createWebHistory } from 'vue-router'
import OverviewView from './views/OverviewView.vue'
import TransactionsView from './views/TransactionsView.vue'
import EntryView from './views/EntryView.vue'
import SummaryView from './views/SummaryView.vue'
import DashboardView from './views/DashboardView.vue'
import NotFoundView from './views/NotFoundView.vue'

// 地址和重构前保持一致，旧书签还能用。
// Gin 那边会把这些地址都交给 Vue，刷新页面也不会 404。
export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'overview', component: OverviewView, meta: { title: '概览' } },
    { path: '/transactions', name: 'transactions', component: TransactionsView, meta: { title: '明细' } },
    { path: '/transactions/new', name: 'entry-new', component: EntryView, meta: { title: '记一笔' } },
    { path: '/transactions/:id/edit', name: 'entry-edit', component: EntryView, meta: { title: '改这笔记账' } },
    { path: '/summary', name: 'summary', component: SummaryView, meta: { title: '月报' } },
    { path: '/dashboard', name: 'dashboard', component: DashboardView, meta: { title: '数据汇总' } },
    { path: '/:pathMatch(.*)*', name: 'not-found', component: NotFoundView, meta: { title: '没有这个页面' } },
  ],
  scrollBehavior: () => ({ top: 0 }),
})

router.afterEach((to) => {
  document.title = `${String(to.meta.title ?? '口袋记账')} · 口袋记账`
})
