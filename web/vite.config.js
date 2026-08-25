// Vite 配置：开发端口 5173，/api 代理到 Go 后端 8080
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [vue()],
  server: {
    port: 5173,
    proxy: {
      '/api': 'http://localhost:8080'
    }
  },
  build: {
    outDir: 'dist',
    emptyOutDir: false // 由外部接管 dist 清理，避免删除拦截
  }
})
