import { describe, it, expect, vi, beforeEach } from 'vitest'
import { useNotificationSettings } from './useNotificationSettings'

const getSettingMock = vi.fn()
const saveSettingMock = vi.fn()
vi.mock('../../bindings/sora-agent-studio/core/app', () => ({
  GetSetting: (...args: unknown[]) => getSettingMock(...args),
  SaveSetting: (...args: unknown[]) => saveSettingMock(...args),
}))

beforeEach(() => {
  getSettingMock.mockReset()
  saveSettingMock.mockReset()
})

describe('useNotificationSettings', () => {
  it('mặc định bật khi chưa cấu hình (giá trị rỗng)', async () => {
    getSettingMock.mockResolvedValue('')
    const { enabled, refresh } = useNotificationSettings()
    await refresh()
    expect(enabled.value).toBe(true)
  })

  it('đọc đúng trạng thái tắt đã lưu', async () => {
    getSettingMock.mockResolvedValue('false')
    const { enabled, refresh } = useNotificationSettings()
    await refresh()
    expect(enabled.value).toBe(false)
  })

  it('setEnabled lưu đúng giá trị', async () => {
    const { enabled, setEnabled } = useNotificationSettings()
    await setEnabled(false)
    expect(enabled.value).toBe(false)
    expect(saveSettingMock).toHaveBeenCalledWith('notifications_enabled', 'false')

    await setEnabled(true)
    expect(enabled.value).toBe(true)
    expect(saveSettingMock).toHaveBeenCalledWith('notifications_enabled', 'true')
  })
})
