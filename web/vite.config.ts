import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// 全部页面都是 Vue 单页应用，Gin 在根路径提供服务，
// 所以 base 是 /，打包后的 JS/CSS 在 /assets/ 下面。
// build 直接输出到 internal/web/app，Go 用 go:embed 把它打进二进制。
export default defineConfig({
  plugins: [vue()],
  base: '/',
  build: {
    outDir: '../internal/web/app',
    emptyOutDir: true,
  },
  server: {
    port: 5173,
    proxy: {
      // 开发时前端在 5173，Gin 在 8080。把 /api 转发过去，
      // 页面里就可以一直写相对地址 /api/dashboard，不用写死域名。
      '/api': 'http://127.0.0.1:8080',
    },
  },
})
