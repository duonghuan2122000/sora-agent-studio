import { ref } from 'vue'
import { GetSetting, SaveSetting } from '../../bindings/sora-agent-studio/core/app'

const KEY_NOTIFICATIONS_ENABLED = 'notifications_enabled'

/**
 * T-07: tuỳ chọn bật/tắt OS notification khi có câu trả lời mới (BE đọc ở `notifyIfHidden`,
 * `T-04`/`T-05`). Lưu qua `GetSetting`/`SaveSetting` chung (giống pattern `usePromptSettings`,
 * S-06). Thiếu/rỗng = bật (mặc định, khớp FR-003).
 */
export function useNotificationSettings() {
  const enabled = ref(true)
  const loading = ref(false)

  async function refresh() {
    loading.value = true
    try {
      const v = await GetSetting(KEY_NOTIFICATIONS_ENABLED)
      enabled.value = v !== 'false'
    } finally {
      loading.value = false
    }
  }

  async function setEnabled(value: boolean) {
    enabled.value = value
    await SaveSetting(KEY_NOTIFICATIONS_ENABLED, value ? 'true' : 'false')
  }

  return { enabled, loading, refresh, setEnabled }
}
