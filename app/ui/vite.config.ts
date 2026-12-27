import {defineConfig} from 'vite'
import vue from '@vitejs/plugin-vue'

// Build nằm trong app/core để go:embed đọc được (go:embed không vượt thư mục cha).
export default defineConfig({
  plugins: [vue()],
  build: {
    outDir: '../core/frontend/dist',
    emptyOutDir: true
  }
})
