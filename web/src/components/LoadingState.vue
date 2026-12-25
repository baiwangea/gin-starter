<script setup lang="ts">
withDefaults(defineProps<{ text?: string }>(), { text: '正在加载…' })
</script>

<template>
  <div class="loading panel" aria-live="polite">
    <!-- SpinKit chase：六个点追逐的纯 CSS 加载动画。 -->
    <div class="sk-chase" aria-hidden="true">
      <span v-for="i in 6" :key="i" class="sk-chase-dot"></span>
    </div>
    <p>{{ text }}</p>
  </div>
</template>
