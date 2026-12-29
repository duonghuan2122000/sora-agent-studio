import { ref } from 'vue'
import { GetSetting, SaveSetting } from '../../bindings/sora-agent-studio/core/app'

/** System prompt gốc, dùng cho nút "Khôi phục mặc định" (khớp seed ở migration 0003). */
export const DEFAULT_SYSTEM_PROMPT =
  'Bạn là trợ lý AI của Sora Agent Studio. Nhiệm vụ của bạn là giúp người dùng đọc, chuyển đổi (sang Markdown) và phân tích nội dung từ file PDF, Word, Excel, rồi trả lời câu hỏi dựa trên nội dung đó một cách chính xác, ngắn gọn, có trích dẫn nguồn khi phù hợp. Nếu không chắc hoặc thiếu dữ liệu, hãy nói rõ thay vì suy đoán.'

const KEY_SYSTEM_PROMPT = 'system_prompt'
const KEY_USER_PROMPT_DEFAULT = 'user_prompt_default'

/**
 * Composable quản lý đọc/lưu system prompt + user prompt mặc định qua IPC
 * GetSetting/SaveSetting (S-06). Dùng cho tab "Prompt & Instruction" của CaiDatView (S-07).
 */
export function usePromptSettings() {
  const systemPrompt = ref('')
  const userPromptDefault = ref('')
  const loading = ref(false)
  const saving = ref(false)
  const error = ref<string | null>(null)

  async function refresh() {
    loading.value = true
    error.value = null
    try {
      const [sp, up] = await Promise.all([
        GetSetting(KEY_SYSTEM_PROMPT),
        GetSetting(KEY_USER_PROMPT_DEFAULT),
      ])
      systemPrompt.value = sp || DEFAULT_SYSTEM_PROMPT
      userPromptDefault.value = up
    } catch (e) {
      error.value = e instanceof Error ? e.message : String(e)
    } finally {
      loading.value = false
    }
  }

  async function save() {
    saving.value = true
    error.value = null
    try {
      await Promise.all([
        SaveSetting(KEY_SYSTEM_PROMPT, systemPrompt.value),
        SaveSetting(KEY_USER_PROMPT_DEFAULT, userPromptDefault.value),
      ])
    } catch (e) {
      error.value = e instanceof Error ? e.message : String(e)
    } finally {
      saving.value = false
    }
  }

  function restoreDefault() {
    systemPrompt.value = DEFAULT_SYSTEM_PROMPT
  }

  return { systemPrompt, userPromptDefault, loading, saving, error, refresh, save, restoreDefault }
}
