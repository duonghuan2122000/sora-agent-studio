import { ref } from 'vue'
import { ListConversations } from '../../bindings/sora-agent-studio/core/app'
import type { Conversation } from '../shared/types'

/**
 * R-15: state singleton (module-level) cho "Lịch sử hội thoại" — dùng chung giữa `AppShell.vue`
 * (hiển thị danh sách + nút "Phiên hỏi đáp mới" ở cấp menu chính, luôn thấy dù đang ở màn nào)
 * và `HoiDapView.vue` (nơi thật sự mở/khởi tạo hội thoại qua `useChat`). Dự án chưa dùng Pinia
 * (xem CLAUDE.md) nên 1 module-level ref là đủ, không cần thêm store.
 *
 * `pendingConversationId`/`pendingNonce`: khi bấm 1 mục lịch sử ở AppShell, `HoiDapView` watch
 * `pendingNonce` (tăng mỗi lần bấm, kể cả bấm lại đúng id cũ) để tự mở đúng hội thoại đó.
 * `newSessionNonce`: tương tự cho nút "Phiên hỏi đáp mới".
 */
const historyItems = ref<Conversation[]>([])
const activeConversationId = ref(0)
const pendingConversationId = ref<number | null>(null)
const pendingNonce = ref(0)
const newSessionNonce = ref(0)

async function loadHistory() {
  historyItems.value = (await ListConversations()) ?? []
}

function openFromHistory(id: number) {
  pendingConversationId.value = id
  pendingNonce.value++
}

function requestNewSession() {
  newSessionNonce.value++
}

/** Chỉ dùng trong test để tránh state singleton rò rỉ giữa các `it()`. */
export function resetConversationHistory() {
  historyItems.value = []
  activeConversationId.value = 0
  pendingConversationId.value = null
  pendingNonce.value = 0
  newSessionNonce.value = 0
}

export function useConversationHistory() {
  return {
    historyItems,
    activeConversationId,
    pendingConversationId,
    pendingNonce,
    newSessionNonce,
    loadHistory,
    openFromHistory,
    requestNewSession,
  }
}
