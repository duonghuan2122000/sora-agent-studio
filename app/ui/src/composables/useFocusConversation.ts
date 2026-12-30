import { onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { Events } from '@wailsio/runtime'
import { FOCUS_CONVERSATION } from '../shared/events'
import type { FocusConversationEvent } from '../shared/types'
import { useConversationHistory } from './useConversationHistory'

/**
 * T-06: lắng nghe FOCUS_CONVERSATION (phát khi click OS notification, T-05) → mở đúng hội
 * thoại, tái dùng nguyên cơ chế `openFromHistory`/`pendingConversationId`/`pendingNonce` đã có
 * cho "Lịch sử hội thoại" (R-15): `HoiDapView` watch `pendingNonce` để tự `loadConversation`.
 * Điều hướng sang `/hoi-dap` nếu đang ở màn khác, giống `AppShell.openHistoryItem`.
 */
export function useFocusConversation() {
  const router = useRouter()
  const { openFromHistory } = useConversationHistory()

  const off = Events.On(FOCUS_CONVERSATION, (ev) => {
    const payload = ev.data as FocusConversationEvent
    openFromHistory(payload.conversationId)
    if (router.currentRoute.value.path !== '/hoi-dap') router.push('/hoi-dap')
  })
  onUnmounted(off)
}
