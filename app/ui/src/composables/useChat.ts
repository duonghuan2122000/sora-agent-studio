import { ref } from 'vue'
import { SendMessage } from '../../wailsjs/go/main/App'
import type { Message } from '../shared/types'

/**
 * Composable gửi/nhận câu hỏi tự do qua IPC thật `SendMessage` (M-08), lưu lịch sử
 * qua M-07. Không xử lý câu hỏi kèm file (xem làn A).
 */
export function useChat() {
  const conversationId = ref(0)
  const messages = ref<Message[]>([])
  const sending = ref(false)
  const error = ref<string | null>(null)

  async function send(content: string) {
    const text = content.trim()
    if (!text || sending.value) return

    error.value = null
    messages.value.push({
      id: 0,
      conversationId: conversationId.value,
      role: 'user',
      content: text,
      createdAt: '',
    })

    sending.value = true
    try {
      const assistantMsg = await SendMessage(conversationId.value, text)
      conversationId.value = assistantMsg.conversationId
      messages.value.push(assistantMsg)
    } catch (e) {
      error.value = e instanceof Error ? e.message : String(e)
    } finally {
      sending.value = false
    }
  }

  return { conversationId, messages, sending, error, send }
}
