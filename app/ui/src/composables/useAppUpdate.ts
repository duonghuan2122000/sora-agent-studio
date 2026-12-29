import { ref } from 'vue'
import { Events } from '@wailsio/runtime'
import { CheckForUpdate } from '../../bindings/sora-agent-studio/core/app'
import { UPDATE_AVAILABLE } from '../shared/events'
import type { UpdateCheckResult } from '../shared/types'

/**
 * U-07: state singleton (module-level, như useConversationHistory) cho banner thông báo
 * cập nhật — dùng chung giữa AppShell (hiển thị) và chỗ gọi checkForUpdate() lúc mở app.
 * `dismissed` không lưu bền (localStorage/SQLite) — chỉ trong phiên hiện tại, theo spec.
 */
const updateInfo = ref<UpdateCheckResult | null>(null)
const dismissed = ref(false)

Events.On(UPDATE_AVAILABLE, (ev) => {
  updateInfo.value = ev.data as UpdateCheckResult
})

async function checkForUpdate() {
  try {
    const result = await CheckForUpdate()
    if (result?.available) updateInfo.value = result
  } catch {
    // Lỗi mạng/máy chủ khi kiểm tra cập nhật không phải lỗi nghiêm trọng — bỏ qua, không hiện banner.
  }
}

function dismiss() {
  dismissed.value = true
}

export function useAppUpdate() {
  return { updateInfo, dismissed, checkForUpdate, dismiss }
}

/** Chỉ dùng trong test để tránh state singleton rò rỉ giữa các it(). */
export function resetAppUpdate() {
  updateInfo.value = null
  dismissed.value = false
}
