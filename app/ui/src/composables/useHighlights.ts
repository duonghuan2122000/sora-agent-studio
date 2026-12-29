import { ref } from 'vue'
import { AnalyzeHighlights } from '../../bindings/sora-agent-studio/core/app'
import type { HighlightCard } from '../shared/types'

/**
 * Composable gọi IPC thật `AnalyzeHighlights` (A-06) để nạp dữ liệu cho panel
 * "Chỉ số nổi bật" (UI tĩnh từ M-04). `analyze(fileId)` dùng cho cả lần hiện panel
 * đầu tiên lẫn nút "Phân tích lại" — luôn hỏi lại model, không cache ở FE.
 */
export function useHighlights() {
  const cards = ref<HighlightCard[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)

  async function analyze(fileId: number) {
    loading.value = true
    error.value = null
    try {
      const result = await AnalyzeHighlights(fileId)
      cards.value = result.cards ?? []
    } catch (e) {
      error.value = e instanceof Error ? e.message : String(e)
    } finally {
      loading.value = false
    }
  }

  return { cards, loading, error, analyze }
}
