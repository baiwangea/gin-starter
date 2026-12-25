import { ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { currentMonth, isMonth } from './utils'

// 月份放在地址栏 ?month=2026-12 里。
// 从概览点进明细、月报、汇总时，还是同一个月；刷新和分享链接也不会丢。
export function useMonth() {
  const route = useRoute()
  const router = useRouter()
  const month = ref(isMonth(route.query.month) ? route.query.month : currentMonth())

  watch(month, (value) => {
    if (isMonth(value) && route.query.month !== value) {
      void router.replace({ query: { ...route.query, month: value } })
    }
  })

  return month
}
