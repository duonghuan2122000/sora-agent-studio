import { onUnmounted, ref, type Ref } from 'vue'
import { Events } from '@wailsio/runtime'
import { SendMessage, GetOrConvert, GetConversation } from '../../bindings/sora-agent-studio/core/app'
import { CHAT_PROCESSING_STEP, CHAT_STREAM_CHUNK } from '../shared/events'
import type {
  ChatStreamChunkEvent,
  ContextUsage,
  CrawledPage,
  GeneratedFile,
  Message,
  MessageBlock,
  ProcessingStep,
  ProcessingStepEvent,
} from '../shared/types'
import type { SessionFileItem } from './useSessionFiles'

/** Message hiển thị trong chat — thêm markdownFile khi là khối trả lời markdown cục bộ (D-05),
 * crawledPage khi câu trả lời có kèm nội dung đã crawl từ URL (K-06), generatedFile khi BE nhận
 * diện AI tự sinh nội dung dạng file kết quả qua chỉ báo cuối response (V-06, nay suy ra từ
 * blocks), blocks là danh sách phần (text/file) của câu trả lời AI (V2-02/V2-03). */
export interface ChatMessage extends Message {
  markdownFile?: { id: number; name: string; content: string; error?: string }
  crawledPage?: CrawledPage
  generatedFile?: GeneratedFile
  blocks?: MessageBlock[]
}

const MARKDOWN_INTENT_RE = /markdown|dạng md|định dạng md/i
const NETWORK_ERROR_RE = /hết thời gian chờ|không kết nối được/

/** Phân loại message lỗi của SendMessage thành loại thẻ lỗi hiển thị (X-02). */
export function classifyChatError(message: string): 'network' | 'unknown' {
  return NETWORK_ERROR_RE.test(message) ? 'network' : 'unknown'
}

/**
 * Composable gửi/nhận câu hỏi tự do qua IPC thật `SendMessage` (M-08), lưu lịch sử
 * qua M-07. Câu hỏi nhận diện ý định "xem nội dung markdown" (D-05) được xử lý cục bộ
 * bằng `GetOrConvert`, không gọi LLM/không lưu vào lịch sử hội thoại.
 * Lỗi khi gửi câu hỏi (X-02) được phân loại mạng/không xác định qua `errorKind`, và
 * `retry()` gửi lại đúng câu hỏi (+ fileID) vừa thất bại, không tạo thêm bong bóng câu hỏi.
 */
export function useChat(sessionFiles: Ref<SessionFileItem[]> = ref([])) {
  const conversationId = ref(0)
  const messages = ref<ChatMessage[]>([])
  const sending = ref(false)
  const error = ref<string | null>(null)
  // X-02: loại thẻ lỗi hiện tại (null = không có lỗi) + câu hỏi/fileID vừa thất bại để "Thử lại".
  const errorKind = ref<'network' | 'unknown' | null>(null)
  const lastFailed = ref<{ text: string; fileID: number } | null>(null)
  // X-01: used/total token thật nhận từ BE sau mỗi lượt chat (0 trước lượt chat đầu tiên).
  const contextUsage = ref<ContextUsage>({ used: 0, total: 0 })
  // A-05: các bước xử lý thật khi câu hỏi có chọn file làm ngữ cảnh — rỗng = không hiện khối bước.
  const processingSteps = ref<ProcessingStep[]>([])
  // PG-02: còn tin nhắn cũ hơn để tải thêm hay không (theo HasMore của GetConversation, PG-01).
  const hasMore = ref(false)
  // PG-02: đang tải nội dung hội thoại được chọn (thay cả khung chat bằng loading state).
  const loadingConversation = ref(false)
  // PG-02: đang tải thêm tin nhắn cũ hơn (cuộn lên đầu) — tách riêng để không chặn lẫn nhau.
  const loadingMore = ref(false)

  const offProcessingStep = Events.On(CHAT_PROCESSING_STEP, (ev) => {
    const payload = ev.data as ProcessingStepEvent
    const existing = processingSteps.value.find((s) => s.label === payload.step)
    if (existing) {
      existing.status = payload.status
    } else {
      processingSteps.value.push({ label: payload.step, status: payload.status })
    }
  })
  onUnmounted(offProcessingStep)

  // R-09: vị trí của bong bóng assistant tạm đang hiện dần trong `messages.value` (-1 =
  // không có lượt nào đang stream). Chỉ 1 lượt chạy tại một thời điểm (chặn bởi `sending`),
  // nên không cần so khớp conversationId khi conversationId.value vẫn là 0 (hội thoại mới).
  // R-09: PHẢI mutate qua `messages.value[streamingIndex]` (proxy reactive của mảng), không
  // giữ tham chiếu object thường rồi mutate trực tiếp (`let streamingMessage = {...}`) — object
  // thường đó không phải proxy nên set không kích hoạt re-render; UI chỉ nhảy lên 1 lần ở lần
  // render kế tiếp (đây chính là nguyên nhân thật của bug: Vue reactivity không bám theo từng
  // chunk, không phải do BE gộp SSE).
  let streamingIndex = -1
  const offStreamChunk = Events.On(CHAT_STREAM_CHUNK, (ev) => {
    const payload = ev.data as ChatStreamChunkEvent
    if (streamingIndex === -1) return
    const streamingMessage = messages.value[streamingIndex]
    if (!streamingMessage) return
    if (conversationId.value !== 0 && payload.conversationId !== conversationId.value) return
    streamingMessage.content += payload.delta
  })
  onUnmounted(offStreamChunk)

  /** fileID (A-05): file đã nạp trong phiên dùng làm ngữ cảnh câu hỏi; 0 = chat tự do như cũ. */
  async function send(content: string, fileID = 0) {
    const text = content.trim()
    if (!text || sending.value) return

    error.value = null
    errorKind.value = null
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

    await doSend(text, fileID)
  }

  /** Gửi lại đúng câu hỏi/fileID vừa thất bại (X-02) — không tạo thêm bong bóng câu hỏi mới. */
  async function retry() {
    if (!lastFailed.value || sending.value) return
    error.value = null
    errorKind.value = null
    const { text, fileID } = lastFailed.value
    await doSend(text, fileID)
  }

  async function doSend(text: string, fileID: number) {
    sending.value = true
    // R-04/R-09: bong bóng assistant tạm, nối dần nội dung qua CHAT_STREAM_CHUNK trong lúc
    // chờ — lưu lại index thay vì tham chiếu object (xem ghi chú ở offStreamChunk).
    messages.value.push({
      id: 0,
      conversationId: conversationId.value,
      role: 'assistant',
      content: '',
      createdAt: '',
    })
    streamingIndex = messages.value.length - 1
    try {
      const reply = await SendMessage(conversationId.value, text, fileID)
      conversationId.value = reply.message.conversationId
      const message: ChatMessage = {
        ...reply.message,
        crawledPage: reply.crawledPage ?? undefined,
        generatedFile: reply.generatedFile ?? undefined,
        blocks: reply.blocks ?? undefined,
      }
      if (streamingIndex !== -1) {
        messages.value.splice(streamingIndex, 1, message)
      } else {
        messages.value.push(message)
      }
      contextUsage.value = reply.contextUsage
      lastFailed.value = null
    } catch (e) {
      const message = e instanceof Error ? e.message : String(e)
      error.value = message
      errorKind.value = classifyChatError(message)
      lastFailed.value = { text, fileID }
      if (streamingIndex !== -1) messages.value.splice(streamingIndex, 1)
    } finally {
      streamingIndex = -1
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

  /** R-01: tải đúng lịch sử tin nhắn của một hội thoại đã lưu vào khung chat.
   * PG-02: hiện loading state trong lúc tải (loadingConversation), ghi nhận hasMore để
   * biết còn tin nhắn cũ hơn có thể tải thêm hay không (loadMoreHistory). */
  async function loadConversation(id: number) {
    loadingConversation.value = true
    try {
      const detail = await GetConversation(id, 0, 0)
      conversationId.value = detail.conversation.id
      messages.value = (detail.messages ?? []).map((m) => ({
        ...m,
        generatedFile: m.generatedFile ?? undefined,
        blocks: m.blocks ?? undefined,
      }))
      hasMore.value = detail.hasMore
      error.value = null
      errorKind.value = null
      lastFailed.value = null
      processingSteps.value = []
    } finally {
      loadingConversation.value = false
    }
  }

  /** PG-02: cuộn lên đầu khung chat → tải thêm tối đa 20 tin nhắn cũ hơn, nối vào đầu
   * danh sách hiện có. Không làm gì nếu đang tải, đã hết tin cũ hơn, hoặc chưa có tin
   * nhắn nào (chưa biết beforeMessageID để tải tiếp). */
  async function loadMoreHistory() {
    if (loadingMore.value || !hasMore.value || messages.value.length === 0) return
    const beforeMessageID = messages.value[0].id
    loadingMore.value = true
    try {
      const detail = await GetConversation(conversationId.value, beforeMessageID, 20)
      const older = (detail.messages ?? []).map((m) => ({
        ...m,
        generatedFile: m.generatedFile ?? undefined,
        blocks: m.blocks ?? undefined,
      }))
      messages.value = [...older, ...messages.value]
      hasMore.value = detail.hasMore
    } finally {
      loadingMore.value = false
    }
  }

  /** R-01: "Phiên hỏi đáp mới" — về khung chat trống, không xoá hội thoại cũ. */
  function reset() {
    conversationId.value = 0
    messages.value = []
    error.value = null
    errorKind.value = null
    lastFailed.value = null
    processingSteps.value = []
    contextUsage.value = { used: 0, total: 0 }
    hasMore.value = false
  }

  return {
    conversationId,
    messages,
    sending,
    error,
    errorKind,
    contextUsage,
    processingSteps,
    hasMore,
    loadingConversation,
    loadingMore,
    send,
    retry,
    loadConversation,
    loadMoreHistory,
    reset,
  }
}
