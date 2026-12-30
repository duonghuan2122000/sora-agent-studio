import { defineComponent, h, ref } from 'vue'
import { mount } from '@vue/test-utils'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import type { Message } from '../shared/types'
import type { SessionFileItem } from './useSessionFiles'

const sendMessageMock = vi.fn()
const getOrConvertMock = vi.fn()
const getConversationMock = vi.fn()

const { listeners } = vi.hoisted(() => ({
  listeners: {} as Record<string, ((...args: unknown[]) => void)[]>,
}))

vi.mock('@wailsio/runtime', () => ({
  Events: {
    On: vi.fn((event: string, cb: (...args: unknown[]) => void) => {
      listeners[event] = listeners[event] ?? []
      listeners[event].push(cb)
      return () => {
        listeners[event] = (listeners[event] ?? []).filter((f) => f !== cb)
      }
    }),
  },
}))

vi.mock('../../bindings/sora-agent-studio/core/app', () => ({
  SendMessage: (...args: unknown[]) => sendMessageMock(...args),
  GetOrConvert: (...args: unknown[]) => getOrConvertMock(...args),
  GetConversation: (...args: unknown[]) => getConversationMock(...args),
}))

function emit(event: string, payload: unknown) {
  for (const cb of listeners[event] ?? []) cb({ name: event, data: payload })
}

describe('useChat', () => {
  beforeEach(() => {
    sendMessageMock.mockReset()
    getOrConvertMock.mockReset()
    getConversationMock.mockReset()
    for (const key of Object.keys(listeners)) delete listeners[key]
  })

  it('thêm message user ngay lập tức rồi message assistant khi IPC trả về', async () => {
    const { useChat } = await import('./useChat')
    const message: Message = { id: 2, conversationId: 7, role: 'assistant', content: 'chào bạn', createdAt: 'x' }
    sendMessageMock.mockResolvedValue({ message, contextUsage: { used: 42, total: 8192 } })

    const chat = useChat()
    await chat.send('xin chào')

    expect(sendMessageMock).toHaveBeenCalledWith(0, 'xin chào', 0)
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

  it('truyền đúng fileID đã chọn cho SendMessage (A-05)', async () => {
    const { useChat } = await import('./useChat')
    const message: Message = { id: 2, conversationId: 7, role: 'assistant', content: 'trả lời theo file', createdAt: 'x' }
    sendMessageMock.mockResolvedValue({ message, contextUsage: { used: 10, total: 8192 } })

    const chat = useChat()
    await chat.send('câu hỏi về file', 9)

    expect(sendMessageMock).toHaveBeenCalledWith(0, 'câu hỏi về file', 9)
  })

  it('processingSteps gom các bước thật từ event chat:processing-step và reset khi gửi câu hỏi mới (A-05)', async () => {
    const { useChat } = await import('./useChat')
    sendMessageMock.mockImplementationOnce(async () => {
      emit('chat:processing-step', { step: 'Đọc nội dung file', status: 'doing' })
      emit('chat:processing-step', { step: 'Đọc nội dung file', status: 'done' })
      emit('chat:processing-step', { step: 'Soạn câu trả lời', status: 'doing' })
      return {
        message: { id: 1, conversationId: 1, role: 'assistant', content: 'ok', createdAt: 'x' },
        contextUsage: { used: 1, total: 8192 },
      }
    })
    sendMessageMock.mockResolvedValueOnce({
      message: { id: 2, conversationId: 1, role: 'assistant', content: 'ok 2', createdAt: 'x' },
      contextUsage: { used: 2, total: 8192 },
    })

    const chat = useChat()
    await chat.send('câu hỏi về file', 9)

    expect(chat.processingSteps.value).toEqual([
      { label: 'Đọc nội dung file', status: 'done' },
      { label: 'Soạn câu trả lời', status: 'doing' },
    ])

    await chat.send('câu hỏi khác không kèm file', 0)
    expect(chat.processingSteps.value).toEqual([])
  })

  it('phân loại lỗi mạng theo nội dung message (X-02)', async () => {
    const { useChat } = await import('./useChat')
    sendMessageMock.mockRejectedValue(new Error('không kết nối được: dial tcp lỗi'))

    const chat = useChat()
    await chat.send('xin chào')

    expect(chat.errorKind.value).toBe('network')
  })

  it('phân loại lỗi không xác định khi message không khớp mẫu lỗi mạng (X-02)', async () => {
    const { useChat } = await import('./useChat')
    sendMessageMock.mockRejectedValue(new Error('server trả về lỗi 500'))

    const chat = useChat()
    await chat.send('xin chào')

    expect(chat.errorKind.value).toBe('unknown')
  })

  it('lỗi crawl URL thật (K3-03) hiện đúng message thật, không phải message mặc định', async () => {
    const { useChat } = await import('./useChat')
    const crawlErrorMessage = 'lấy nội dung trang "https://example.com" thất bại: tải trang thất bại: timeout'
    sendMessageMock.mockRejectedValue(new Error(crawlErrorMessage))

    const chat = useChat()
    await chat.send('xem giúp https://example.com')

    expect(chat.error.value).toBe(crawlErrorMessage)
    expect(chat.errorKind.value).toBe('unknown')
  })

  it('lỗi crawl không để lại bong bóng trả lời giả, chỉ còn message user (K3-05)', async () => {
    const { useChat } = await import('./useChat')
    const crawlErrorMessage = 'lấy nội dung trang "https://example.com" thất bại: tải trang thất bại: timeout'
    sendMessageMock.mockRejectedValue(new Error(crawlErrorMessage))

    const chat = useChat()
    await chat.send('xem giúp https://example.com')

    expect(chat.messages.value).toHaveLength(1)
    expect(chat.messages.value[0].role).toBe('user')
    expect(chat.error.value).toBe(crawlErrorMessage)
    expect(chat.errorKind.value).toBe('unknown')
  })

  it('retry() gửi lại đúng câu hỏi/fileID vừa thất bại, không thêm message user mới (X-02)', async () => {
    const { useChat } = await import('./useChat')
    sendMessageMock.mockRejectedValueOnce(new Error('hết thời gian chờ kết nối tới http://x'))
    const message: Message = { id: 3, conversationId: 1, role: 'assistant', content: 'ok sau retry', createdAt: 'x' }
    sendMessageMock.mockResolvedValueOnce({ message, contextUsage: { used: 5, total: 8192 } })

    const chat = useChat()
    await chat.send('câu hỏi về file', 9)
    expect(chat.errorKind.value).toBe('network')
    expect(chat.messages.value).toHaveLength(1)

    await chat.retry()

    expect(sendMessageMock).toHaveBeenLastCalledWith(0, 'câu hỏi về file', 9)
    expect(chat.messages.value).toHaveLength(2)
    expect(chat.messages.value[0].role).toBe('user')
    expect(chat.messages.value[1]).toEqual(message)
    expect(chat.errorKind.value).toBeNull()
    expect(chat.error.value).toBeNull()
  })

  it('retry() không làm gì khi chưa từng có lỗi', async () => {
    const { useChat } = await import('./useChat')
    const chat = useChat()

    await chat.retry()

    expect(sendMessageMock).not.toHaveBeenCalled()
  })

  it('nối dần nội dung từ chat:stream-chunk rồi chốt bằng kết quả SendMessage (R-04)', async () => {
    const { useChat } = await import('./useChat')
    const message: Message = { id: 2, conversationId: 7, role: 'assistant', content: 'chào bạn', createdAt: 'x' }
    sendMessageMock.mockImplementationOnce(async () => {
      emit('chat:stream-chunk', { conversationId: 7, delta: 'chào' })
      emit('chat:stream-chunk', { conversationId: 7, delta: ' bạn' })
      return { message, contextUsage: { used: 42, total: 8192 } }
    })

    const chat = useChat()
    const promise = chat.send('xin chào')
    await Promise.resolve()
    expect(chat.messages.value[1].content).toBe('chào bạn')
    await promise

    expect(chat.messages.value).toHaveLength(2)
    expect(chat.messages.value[1]).toEqual(message)
  })

  it('DOM re-render theo từng chat:stream-chunk, không dồn 1 lần khi SendMessage resolve (R-09)', async () => {
    // Bug thật (R-09): FE từng giữ "streamingMessage" là 1 biến closure trỏ tới object thường
    // rồi mutate trực tiếp lên biến đó thay vì mutate qua messages.value[index] — object thường
    // đó không đi qua proxy reactive của mảng nên Vue không coi là đã đổi: GIÁ TRỊ dữ liệu vẫn
    // đúng (unit test đọc .value thấy đúng), nhưng KHÔNG CÓ re-render nào kích hoạt cho tới khi
    // object bị thay hẳn lúc SendMessage resolve — đúng như người dùng quan sát "hiện trọn vẹn
    // một lần". Test này mount component thật và kiểm tra DOM đã cập nhật ngay sau từng chunk
    // (trước khi SendMessage resolve), không chỉ kiểm tra giá trị trong bộ nhớ.
    const { useChat } = await import('./useChat')
    const message: Message = { id: 2, conversationId: 7, role: 'assistant', content: 'chào bạn', createdAt: 'x' }
    const seenInDom: string[] = []
    const wrapper = mount(
      defineComponent({
        setup() {
          const chat = useChat()
          return { chat }
        },
        render() {
          return h(
            'div',
            this.chat.messages.value.map((m: { content: string }) => h('p', m.content)),
          )
        },
      }),
    )
    sendMessageMock.mockImplementationOnce(async () => {
      emit('chat:stream-chunk', { conversationId: 7, delta: 'chào' })
      await wrapper.vm.$nextTick()
      seenInDom.push(wrapper.findAll('p')[1]?.text() ?? '')
      emit('chat:stream-chunk', { conversationId: 7, delta: ' bạn' })
      await wrapper.vm.$nextTick()
      seenInDom.push(wrapper.findAll('p')[1]?.text() ?? '')
      return { message, contextUsage: { used: 42, total: 8192 } }
    })

    await wrapper.vm.chat.send('xin chào')

    // DOM phải phản ánh đúng nội dung cộng dồn NGAY SAU từng chunk — không rỗng (chưa re-render)
    // và không nhảy thẳng lên nội dung cuối chỉ sau khi SendMessage resolve.
    expect(seenInDom).toEqual(['chào', 'chào bạn'])
  })

  it('bỏ qua chunk không đang chờ sau khi SendMessage đã resolve (R-04)', async () => {
    const { useChat } = await import('./useChat')
    const message: Message = { id: 2, conversationId: 7, role: 'assistant', content: 'ok', createdAt: 'x' }
    sendMessageMock.mockResolvedValue({ message, contextUsage: { used: 1, total: 8192 } })

    const chat = useChat()
    await chat.send('xin chào')
    emit('chat:stream-chunk', { conversationId: 7, delta: 'rác' })

    expect(chat.messages.value[1]).toEqual(message)
  })

  it('PG-02: loadConversation set loadingConversation true→false quanh await, ghi nhận hasMore', async () => {
    const { useChat } = await import('./useChat')
    const conv = { id: 5, title: 'A', createdAt: 'x', updatedAt: 'x' }
    const msgs: Message[] = [{ id: 21, conversationId: 5, role: 'user', content: 'a', createdAt: 'x' }]
    let resolveFn!: (v: unknown) => void
    getConversationMock.mockReturnValue(new Promise((resolve) => { resolveFn = resolve }))

    const chat = useChat()
    const p = chat.loadConversation(5)
    expect(chat.loadingConversation.value).toBe(true)
    resolveFn({ conversation: conv, messages: msgs, hasMore: true })
    await p

    expect(chat.loadingConversation.value).toBe(false)
    expect(chat.hasMore.value).toBe(true)
    expect(chat.messages.value).toHaveLength(1)
    expect(getConversationMock).toHaveBeenCalledWith(5, 0, 0)
  })

  it('PG-02: loadMoreHistory gọi đúng beforeMessageID, nối tin cũ vào đầu danh sách', async () => {
    const { useChat } = await import('./useChat')
    const conv = { id: 5, title: 'A', createdAt: 'x', updatedAt: 'x' }
    getConversationMock.mockResolvedValueOnce({
      conversation: conv,
      messages: [{ id: 21, conversationId: 5, role: 'user', content: 'tin mới', createdAt: 'x' }],
      hasMore: true,
    })
    const chat = useChat()
    await chat.loadConversation(5)

    getConversationMock.mockResolvedValueOnce({
      conversation: conv,
      messages: [{ id: 10, conversationId: 5, role: 'user', content: 'tin cũ', createdAt: 'x' }],
      hasMore: false,
    })
    await chat.loadMoreHistory()

    expect(getConversationMock).toHaveBeenLastCalledWith(5, 21, 20)
    expect(chat.messages.value.map((m) => m.id)).toEqual([10, 21])
    expect(chat.hasMore.value).toBe(false)
  })

  it('PG-02: loadMoreHistory không gọi API khi hasMore=false', async () => {
    const { useChat } = await import('./useChat')
    getConversationMock.mockResolvedValueOnce({
      conversation: { id: 5, title: 'A', createdAt: 'x', updatedAt: 'x' },
      messages: [{ id: 21, conversationId: 5, role: 'user', content: 'tin', createdAt: 'x' }],
      hasMore: false,
    })
    const chat = useChat()
    await chat.loadConversation(5)
    getConversationMock.mockClear()

    await chat.loadMoreHistory()

    expect(getConversationMock).not.toHaveBeenCalled()
  })

  it('PG-02: loadMoreHistory không gọi chồng khi đang tải (loadingMore)', async () => {
    const { useChat } = await import('./useChat')
    getConversationMock.mockResolvedValueOnce({
      conversation: { id: 5, title: 'A', createdAt: 'x', updatedAt: 'x' },
      messages: [{ id: 21, conversationId: 5, role: 'user', content: 'tin', createdAt: 'x' }],
      hasMore: true,
    })
    const chat = useChat()
    await chat.loadConversation(5)

    let resolveFn!: (v: unknown) => void
    getConversationMock.mockReturnValueOnce(new Promise((resolve) => { resolveFn = resolve }))
    const p1 = chat.loadMoreHistory()
    const p2 = chat.loadMoreHistory()
    resolveFn({ conversation: { id: 5, title: 'A', createdAt: 'x', updatedAt: 'x' }, messages: [], hasMore: false })
    await Promise.all([p1, p2])

    expect(getConversationMock).toHaveBeenCalledTimes(2) // 1 lần loadConversation + 1 lần loadMoreHistory (p2 bị chặn)
  })
})
