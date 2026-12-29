import { describe, it, expect, vi, beforeEach } from 'vitest'

const analyzeHighlightsMock = vi.fn()

vi.mock('../../bindings/sora-agent-studio/core/app', () => ({
  AnalyzeHighlights: (...args: unknown[]) => analyzeHighlightsMock(...args),
}))

describe('useHighlights', () => {
  beforeEach(() => {
    analyzeHighlightsMock.mockReset()
  })

  it('nạp cards thật khi AnalyzeHighlights thành công', async () => {
    const { useHighlights } = await import('./useHighlights')
    const cards = [{ label: 'Doanh thu Q4', value: '4.82 tỷ ₫', note: '↑ 12.4% so với Q3' }]
    analyzeHighlightsMock.mockResolvedValue({ cards })

    const highlights = useHighlights()
    await highlights.analyze(5)

    expect(analyzeHighlightsMock).toHaveBeenCalledWith(5)
    expect(highlights.cards.value).toEqual(cards)
    expect(highlights.loading.value).toBe(false)
    expect(highlights.error.value).toBeNull()
  })

  it('báo lỗi và giữ cards rỗng khi IPC thất bại', async () => {
    const { useHighlights } = await import('./useHighlights')
    analyzeHighlightsMock.mockRejectedValue(new Error('gọi model phân tích chỉ số nổi bật thất bại'))

    const highlights = useHighlights()
    await highlights.analyze(5)

    expect(highlights.cards.value).toEqual([])
    expect(highlights.error.value).toBe('gọi model phân tích chỉ số nổi bật thất bại')
    expect(highlights.loading.value).toBe(false)
  })
})
