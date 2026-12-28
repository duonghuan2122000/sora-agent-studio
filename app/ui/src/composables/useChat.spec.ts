import { ref } from 'vue'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import type { Message } from '../shared/types'
import type { SessionFileItem } from './useSessionFiles'

const sendMessageMock = vi.fn()
const getOrConvertMock = vi.fn()

vi.mock('../../wailsjs/go/main/App', () => ({
  SendMessage: (...args: unknown[]) => sendMessageMock(...args),
  GetOrConvert: (...args: unknown[]) => getOrConvertMock(...args),
}))

describe('useChat', () => {
  beforeEach(() => {
    sendMessageMock.mockReset()
    getOrConvertMock.mockReset()
  })

  it('thêm message user ngay lập tức rồi message assistant khi IPC trả về', async () => {
    const { useChat } = await import('./useChat')
    const message: Message = { id: 2, conversationId: 7, role: 'assistant', content: 'chào bạn', createdAt: 'x' }
    sendMessageMock.mockResolvedValue({ message, contextUsage: { used: 42, total: 8192 } })

    const chat = useChat()
    await chat.send('xin chào')

    expect(sendMessageMock).toHaveBeenCalledWith(0, 'xin chào')
    expect(chat.messages.value).toHaveLength(2)
    expect(chat.messages.value[0].role).toBe('user')
    expect(chat.messages.value[1]).toEqual(message)
    expect(chat.conversationId.value).toBe(7)
    expect(chat.error.value).toBeNull()
    expect(chat.contextUsage.value).toEqual({ used: 42, total: 8192 })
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

  it('hỏi xem markdown khi có file done → gọi GetOrConvert, không gọi SendMessage', async () => {
    const { useChat } = await import('./useChat')
    getOrConvertMock.mockResolvedValue('## nội dung thật')
    const sessionFiles = ref<SessionFileItem[]>([{ id: 5, name: 'a.xlsx', ext: 'XLS', status: 'done' }])

    const chat = useChat(sessionFiles)
    await chat.send('cho tôi xem nội dung file này dưới dạng markdown')

    expect(getOrConvertMock).toHaveBeenCalledWith(5)
    expect(sendMessageMock).not.toHaveBeenCalled()
    const reply = chat.messages.value[1]
    expect(reply.markdownFile).toEqual({ id: 5, name: 'a.xlsx', content: '## nội dung thật' })
  })

  it('hỏi xem markdown khi chưa có file done → báo chưa có file, không gọi GetOrConvert', async () => {
    const { useChat } = await import('./useChat')
    const sessionFiles = ref<SessionFileItem[]>([{ id: 5, name: 'a.xlsx', ext: 'XLS', status: 'processing' }])

    const chat = useChat(sessionFiles)
    await chat.send('xem dạng markdown')

    expect(getOrConvertMock).not.toHaveBeenCalled()
    expect(chat.messages.value[1].markdownFile).toBeUndefined()
    expect(chat.messages.value[1].content).toContain('Chưa có file')
  })

  it('GetOrConvert lỗi → ghi lỗi vào markdownFile.error', async () => {
    const { useChat } = await import('./useChat')
    getOrConvertMock.mockRejectedValue(new Error('file không tồn tại'))
    const sessionFiles = ref<SessionFileItem[]>([{ id: 5, name: 'a.xlsx', ext: 'XLS', status: 'done' }])

    const chat = useChat(sessionFiles)
    await chat.send('xem dạng markdown')

    expect(chat.messages.value[1].markdownFile?.error).toBe('file không tồn tại')
  })
})
