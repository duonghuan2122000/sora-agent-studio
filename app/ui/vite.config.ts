import {defineConfig} from 'vite'
import vue from '@vitejs/plugin-vue'

// Build nằm trong app/core để go:embed đọc được (go:embed không vượt thư mục cha).
export default defineConfig({
  plugins: [vue()],
  // wails webview2 proxy dial tcp4 127.0.0.1, vite mặc định bind ::1 (IPv6) nên phải ép host IPv4.
  server: {
    host: '127.0.0.1'
  },
  build: {
    outDir: '../core/frontend/dist',
    emptyOutDir: true
  }
})
