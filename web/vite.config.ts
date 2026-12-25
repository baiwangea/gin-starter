import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// 这个 Vue 页面最后由 Gin 在 /dashboard 下面提供服务，
// 所以 base 要写 /dashboard/，打包后的 JS/CSS 地址才对得上。
// build 直接输出到 internal/web/dashboard，Go 用 go:embed 把它打进二进制。
export default defineConfig({
  plugins: [vue()],
  base: '/dashboard/',
  build: {
    outDir: '../internal/web/dashboard',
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
