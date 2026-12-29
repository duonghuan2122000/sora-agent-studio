import { describe, it, expect, vi, beforeEach } from 'vitest'

const checkForUpdateMock = vi.fn()
let updateAvailableHandler: ((ev: { data: unknown }) => void) | null = null

vi.mock('@wailsio/runtime', () => ({
  Events: {
    On: vi.fn((_name: string, handler: (ev: { data: unknown }) => void) => {
      updateAvailableHandler = handler
      return () => {}
    }),
  },
}))
vi.mock('../../bindings/sora-agent-studio/core/app', () => ({
  CheckForUpdate: () => checkForUpdateMock(),
}))

describe('useAppUpdate', () => {
  beforeEach(async () => {
    checkForUpdateMock.mockReset()
    const { resetAppUpdate } = await import('./useAppUpdate')
    resetAppUpdate()
  })

  it('sets updateInfo when CheckForUpdate reports a newer release', async () => {
    checkForUpdateMock.mockResolvedValue({
      available: true,
      version: '2.0.0',
      downloadUrl: 'https://example.com/binary',
    })
    const { useAppUpdate } = await import('./useAppUpdate')
    const { updateInfo, checkForUpdate } = useAppUpdate()

    await checkForUpdate()

    expect(updateInfo.value).toEqual({
      available: true,
      version: '2.0.0',
      downloadUrl: 'https://example.com/binary',
    })
  })

  it('does not set updateInfo when already up to date', async () => {
    checkForUpdateMock.mockResolvedValue({ available: false, version: '', downloadUrl: '' })
    const { useAppUpdate } = await import('./useAppUpdate')
    const { updateInfo, checkForUpdate } = useAppUpdate()

    await checkForUpdate()

    expect(updateInfo.value).toBeNull()
  })

  it('does not throw and leaves updateInfo null when CheckForUpdate fails', async () => {
    checkForUpdateMock.mockRejectedValue(new Error('network error'))
    const { useAppUpdate } = await import('./useAppUpdate')
    const { updateInfo, checkForUpdate } = useAppUpdate()

    await expect(checkForUpdate()).resolves.not.toThrow()
    expect(updateInfo.value).toBeNull()
  })

  it('dismiss() hides the banner even if checked again', async () => {
    checkForUpdateMock.mockResolvedValue({
      available: true,
      version: '2.0.0',
      downloadUrl: 'https://example.com/binary',
    })
    const { useAppUpdate } = await import('./useAppUpdate')
    const { updateInfo, dismissed, checkForUpdate, dismiss } = useAppUpdate()

    await checkForUpdate()
    expect(updateInfo.value).not.toBeNull()

    dismiss()
    expect(dismissed.value).toBe(true)

    await checkForUpdate()
    expect(dismissed.value).toBe(true)
  })

  it('UPDATE_AVAILABLE event sets updateInfo', async () => {
    const { useAppUpdate } = await import('./useAppUpdate')
    useAppUpdate()

    expect(updateAvailableHandler).not.toBeNull()
    updateAvailableHandler?.({ data: { available: true, version: '3.0.0', downloadUrl: 'x' } })

    const { updateInfo } = useAppUpdate()
    expect(updateInfo.value).toEqual({ available: true, version: '3.0.0', downloadUrl: 'x' })
  })
})
