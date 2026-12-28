import { ref, type Ref } from 'vue'
import { SendMessage, GetOrConvert } from '../../wailsjs/go/main/App'
import type { Message } from '../shared/types'
import type { SessionFileItem } from './useSessionFiles'

/** Message hiển thị trong chat — thêm markdownFile khi là khối trả lời markdown cục bộ (D-05). */
export interface ChatMessage extends Message {
  markdownFile?: { id: number; name: string; content: string; error?: string }
}

const MARKDOWN_INTENT_RE = /markdown|dạng md|định dạng md/i

/**
 * Composable gửi/nhận câu hỏi tự do qua IPC thật `SendMessage` (M-08), lưu lịch sử
 * qua M-07. Câu hỏi nhận diện ý định "xem nội dung markdown" (D-05) được xử lý cục bộ
 * bằng `GetOrConvert`, không gọi LLM/không lưu vào lịch sử hội thoại.
 */
export function useChat(sessionFiles: Ref<SessionFileItem[]> = ref([])) {
  const conversationId = ref(0)
  const messages = ref<ChatMessage[]>([])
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

    if (MARKDOWN_INTENT_RE.test(text)) {
      await answerMarkdownIntent()
      return
    }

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

  /** Trả lời cục bộ cho ý định "xem markdown" — không gọi SendMessage/LLM. */
  async function answerMarkdownIntent() {
    const file = [...sessionFiles.value].reverse().find((f) => f.status === 'done')
    if (!file) {
      messages.value.push({
        id: 0,
        conversationId: conversationId.value,
        role: 'assistant',
        content: 'Chưa có file nào đã nạp xong để xem dưới dạng Markdown.',
        createdAt: '',
      })
      return
    }

    sending.value = true
    try {
      const content = await GetOrConvert(file.id)
      messages.value.push({
        id: 0,
        conversationId: conversationId.value,
        role: 'assistant',
        content: 'Đây là nội dung đã chuyển đổi sang Markdown:',
        createdAt: '',
        markdownFile: { id: file.id, name: file.name, content },
      })
    } catch (e) {
      messages.value.push({
        id: 0,
        conversationId: conversationId.value,
        role: 'assistant',
        content: 'Đây là nội dung đã chuyển đổi sang Markdown:',
        createdAt: '',
        markdownFile: {
          id: file.id,
          name: file.name,
          content: '',
          error: e instanceof Error ? e.message : String(e),
        },
      })
    } finally {
      sending.value = false
    }
  }

  return { conversationId, messages, sending, error, send }
}
