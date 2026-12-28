import { describe, it, expect, vi, beforeEach } from 'vitest'
import type { Message } from '../shared/types'

const sendMessageMock = vi.fn()

vi.mock('../../wailsjs/go/main/App', () => ({
  SendMessage: (...args: unknown[]) => sendMessageMock(...args),
}))

describe('useChat', () => {
  beforeEach(() => {
    sendMessageMock.mockReset()
  })

  it('thêm message user ngay lập tức rồi message assistant khi IPC trả về', async () => {
    const { useChat } = await import('./useChat')
    const reply: Message = { id: 2, conversationId: 7, role: 'assistant', content: 'chào bạn', createdAt: 'x' }
    sendMessageMock.mockResolvedValue(reply)

    const chat = useChat()
    await chat.send('xin chào')

    expect(sendMessageMock).toHaveBeenCalledWith(0, 'xin chào')
    expect(chat.messages.value).toHaveLength(2)
    expect(chat.messages.value[0].role).toBe('user')
    expect(chat.messages.value[1]).toEqual(reply)
    expect(chat.conversationId.value).toBe(7)
    expect(chat.error.value).toBeNull()
  })

  it('giữ nguyên câu hỏi đã gửi và báo lỗi khi IPC thất bại', async () => {
    const { useChat } = await import('./useChat')
    sendMessageMock.mockRejectedValue(new Error('gọi model thất bại'))

    const chat = useChat()
    await chat.send('câu hỏi lỗi')

    expect(chat.messages.value).toHaveLength(1)
    expect(chat.messages.value[0].content).toBe('câu hỏi lỗi')
    expect(chat.error.value).toBe('gọi model thất bại')
  })

  it('không gửi khi nội dung rỗng/toàn khoảng trắng', async () => {
    const { useChat } = await import('./useChat')
    const chat = useChat()

    await chat.send('   ')

    expect(sendMessageMock).not.toHaveBeenCalled()
    expect(chat.messages.value).toHaveLength(0)
  })
})
