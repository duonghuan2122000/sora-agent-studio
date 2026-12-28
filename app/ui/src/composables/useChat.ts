import { onUnmounted, ref, type Ref } from 'vue'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import { SendMessage, GetOrConvert } from '../../wailsjs/go/main/App'
import { CHAT_PROCESSING_STEP } from '../shared/events'
import type { ContextUsage, Message, ProcessingStep, ProcessingStepEvent } from '../shared/types'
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
  // X-01: used/total token thật nhận từ BE sau mỗi lượt chat (0 trước lượt chat đầu tiên).
  const contextUsage = ref<ContextUsage>({ used: 0, total: 0 })
  // A-05: các bước xử lý thật khi câu hỏi có chọn file làm ngữ cảnh — rỗng = không hiện khối bước.
  const processingSteps = ref<ProcessingStep[]>([])

  const offProcessingStep = EventsOn(CHAT_PROCESSING_STEP, (payload: ProcessingStepEvent) => {
    const existing = processingSteps.value.find((s) => s.label === payload.step)
    if (existing) {
      existing.status = payload.status
    } else {
      processingSteps.value.push({ label: payload.step, status: payload.status })
    }
  })
  onUnmounted(offProcessingStep)

  /** fileID (A-05): file đã nạp trong phiên dùng làm ngữ cảnh câu hỏi; 0 = chat tự do như cũ. */
  async function send(content: string, fileID = 0) {
    const text = content.trim()
    if (!text || sending.value) return

    error.value = null
    processingSteps.value = []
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
      const reply = await SendMessage(conversationId.value, text, fileID)
      conversationId.value = reply.message.conversationId
      messages.value.push(reply.message)
      contextUsage.value = reply.contextUsage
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

  return { conversationId, messages, sending, error, contextUsage, processingSteps, send }
}
