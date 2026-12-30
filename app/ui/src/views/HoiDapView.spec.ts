import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount as rawMount, flushPromises, type VueWrapper } from '@vue/test-utils'
import HoiDapView from './HoiDapView.vue'
import type { Message } from '../shared/types'
import { FILE_PARSING_DONE, FILE_PARSING_STARTED, CHAT_PROCESSING_STEP, CHAT_STREAM_CHUNK } from '../shared/events'
import { resetConversationHistory, useConversationHistory } from '../composables/useConversationHistory'

const { uploadFileMock, selectFilesMock, listeners } = vi.hoisted(() => ({
  uploadFileMock: vi.fn(async () => ({ id: 1, path: '', name: '', fileType: '', createdAt: '' })),
  selectFilesMock: vi.fn(async () => [] as string[]),
  listeners: {} as Record<string, ((...args: unknown[]) => void)[]>,
}))

const sendMessageMock = vi.fn()
const listConnectionsMock = vi.fn(async () => [] as unknown[])
const setDefaultConnectionMock = vi.fn()
const getOrConvertMock = vi.fn(async (id: number) => { void id; return '' })
const exportMarkdownFileMock = vi.fn(async (id: number, name: string) => { void id; void name })
const exportMarkdownContentMock = vi.fn(async (content: string, name: string) => { void content; void name })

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

const listConversationsMock = vi.fn(async () => [
  { id: 1, title: 'Tóm tắt báo cáo Q4', createdAt: '', updatedAt: '' },
  { id: 2, title: 'So sánh 2 bảng Excel chi phí', createdAt: '', updatedAt: '' },
])
const getConversationMock = vi.fn(async (id: number, beforeMessageID?: number, limit?: number) => {
  void beforeMessageID
  void limit
  return { conversation: { id, title: '', createdAt: '', updatedAt: '' }, messages: [] as Message[], hasMore: false }
})

vi.mock('../../bindings/sora-agent-studio/core/app', () => ({
  UploadFile: uploadFileMock,
  SelectFiles: selectFilesMock,
  SendMessage: (...args: unknown[]) => sendMessageMock(...args),
  ListConnections: () => listConnectionsMock(),
  SetDefaultConnection: (id: number) => setDefaultConnectionMock(id),
  ListConversations: () => listConversationsMock(),
  GetConversation: (id: number, beforeMessageID: number, limit: number) =>
    getConversationMock(id, beforeMessageID, limit),
  GetOrConvert: (id: number) => getOrConvertMock(id),
  ExportMarkdownFile: (id: number, name: string) => exportMarkdownFileMock(id, name),
  ExportMarkdownContent: (content: string, name: string) => exportMarkdownContentMock(content, name),
}))

function emit(event: string, payload: unknown) {
  for (const cb of listeners[event] ?? []) cb({ name: event, data: payload })
}

async function askQuestion(wrapper: VueWrapper, text: string) {
  await wrapper.find('.sora-hoi-dap__input-bar textarea').setValue(text)
  await wrapper.find('.sora-hoi-dap__input-bar [aria-label="Gửi"]').trigger('click')
  await flushPromises()
}

describe('HoiDapView', () => {
  // R-15: useConversationHistory là state singleton (module-level); mount() giữ watcher của mỗi
  // instance cũ sống đến hết file test nếu không unmount, khiến nhiều instance cùng phản ứng với
  // 1 lần đổi nonce ở test sau — luôn unmount instance của test trước để tránh rò rỉ.
  const mountedWrappers: VueWrapper[] = []
  function mount(...args: Parameters<typeof rawMount>): ReturnType<typeof rawMount> {
    const wrapper = rawMount(...args)
    mountedWrappers.push(wrapper)
    return wrapper
  }

  beforeEach(() => {
    vi.clearAllMocks()
    listConnectionsMock.mockResolvedValue([])
    for (const k of Object.keys(listeners)) delete listeners[k]
    resetConversationHistory()
  })

  afterEach(() => {
    for (const w of mountedWrappers.splice(0)) w.unmount()
  })

  it('renders file panel, header and chat + input bar — không còn file mock (F-06)', async () => {
    const wrapper = mount(HoiDapView)
    await flushPromises()

    // G-01: "File trong phiên này" đã chuyển lên sidebar chung của AppShell, không còn cột riêng ở đây.
    expect(wrapper.find('.sora-hoi-dap__files').exists()).toBe(false)
    // R-15: "Lịch sử hội thoại"/"Phiên hỏi đáp mới" đã chuyển lên AppShell, không còn ở đây.
    expect(wrapper.find('.sora-hoi-dap__new-session').exists()).toBe(false)
    expect(wrapper.find('.sora-hoi-dap__history').exists()).toBe(false)

    // H-02: phiên mới chưa mở hội thoại nào → tiêu đề mặc định, không còn hard-code
    expect(wrapper.find('.sora-hoi-dap__title').text()).toBe('Phiên hỏi đáp mới')
    expect(wrapper.find('.sora-hoi-dap__model-select select').exists()).toBe(true)

    expect(wrapper.find('.sora-hoi-dap__input-bar textarea').exists()).toBe(true)
  })

  it('R-15: AppShell báo mở 1 hội thoại (qua state dùng chung) → gọi GetConversation(id) và tải đúng tin nhắn vào khung chat (R-01)', async () => {
    const msg: Message = { id: 5, conversationId: 2, role: 'assistant', content: 'Nội dung cũ', createdAt: 'x' }
    getConversationMock.mockResolvedValueOnce({
      conversation: { id: 2, title: 'So sánh 2 bảng Excel chi phí', createdAt: '', updatedAt: '' },
      messages: [msg],
      hasMore: false,
    })
    const wrapper = mount(HoiDapView)
    await flushPromises()

    useConversationHistory().openFromHistory(2)
    await flushPromises()

    expect(getConversationMock).toHaveBeenCalledWith(2, 0, 0)
    expect(wrapper.find('.sora-chat-bubble').text()).toContain('Nội dung cũ')
    expect(useConversationHistory().activeConversationId.value).toBe(2)
    // H-02: tiêu đề khung chat đổi đúng theo tiêu đề hội thoại vừa mở
    expect(wrapper.find('.sora-hoi-dap__title').text()).toBe('So sánh 2 bảng Excel chi phí')
  })

  it('bugfix: mở lại hội thoại cũ có blocks (BE tự tái tạo từ định dạng cũ) từ GetConversation → vẫn hiện đúng đoạn text + file chip (V-06/V2-03)', async () => {
    const msg: Message = {
      id: 5,
      conversationId: 2,
      role: 'assistant',
      content: '## Tóm tắt\n\nNội dung thật.',
      createdAt: 'x',
      generatedFile: { name: 'tom-tat.md' },
      blocks: [
        { type: 'text', content: '## Tóm tắt\n\nNội dung thật.' },
        { type: 'file', content: '', filename: 'tom-tat.md' },
      ],
    }
    getConversationMock.mockResolvedValueOnce({
      conversation: { id: 2, title: 'Tóm tắt báo cáo Q4', createdAt: '', updatedAt: '' },
      messages: [msg],
      hasMore: false,
    })
    const wrapper = mount(HoiDapView)
    await flushPromises()

    useConversationHistory().openFromHistory(2)
    await flushPromises()

    const bubbles = wrapper.findAll('.sora-chat-bubble')
    expect(bubbles[0].find('.sora-hoi-dap__markdown').exists()).toBe(true)
    expect(bubbles[0].text()).not.toContain('##')
    expect(bubbles[0].text()).toContain('tom-tat.md')
  })

  it('hội thoại cũ chỉ có content (chưa có blocks, trước V2) → vẫn hiển thị đúng text thường, không lỗi (V2-03, FR-004)', async () => {
    const msg: Message = {
      id: 5,
      conversationId: 2,
      role: 'assistant',
      content: 'Câu trả lời thường, lưu từ trước khi có V2.',
      createdAt: 'x',
    }
    getConversationMock.mockResolvedValueOnce({
      conversation: { id: 2, title: 'Tóm tắt báo cáo Q4', createdAt: '', updatedAt: '' },
      messages: [msg],
      hasMore: false,
    })
    const wrapper = mount(HoiDapView)
    await flushPromises()

    useConversationHistory().openFromHistory(2)
    await flushPromises()

    const bubbles = wrapper.findAll('.sora-chat-bubble')
    expect(bubbles[0].find('.sora-hoi-dap__file-chip-trigger').exists()).toBe(false)
    expect(bubbles[0].text()).toContain('Câu trả lời thường, lưu từ trước khi có V2.')
  })

  it('R-15: AppShell báo "Phiên hỏi đáp mới" (qua state dùng chung) → khung chat về trống, không xoá hội thoại cũ (R-01)', async () => {
    const message: Message = { id: 2, conversationId: 9, role: 'assistant', content: 'Chào bạn!', createdAt: 'x' }
    sendMessageMock.mockResolvedValue({ message, contextUsage: { used: 100, total: 8192 } })
    const wrapper = mount(HoiDapView)
    await askQuestion(wrapper, 'Xin chào')
    expect(wrapper.findAll('.sora-chat-bubble')).toHaveLength(2)

    useConversationHistory().requestNewSession()
    await flushPromises()

    expect(wrapper.findAll('.sora-chat-bubble')).toHaveLength(0)
    expect(listConversationsMock).toHaveBeenCalledTimes(2) // mount + refresh sau khi có conversationId thật, reset không gọi lại
  })

  it('gửi câu hỏi đầu tiên của phiên mới → mục mới xuất hiện trong danh sách sau khi có conversationId thật (R-01)', async () => {
    const message: Message = { id: 2, conversationId: 7, role: 'assistant', content: 'Chào bạn!', createdAt: 'x' }
    sendMessageMock.mockResolvedValue({ message, contextUsage: { used: 100, total: 8192 } })
    const wrapper = mount(HoiDapView)
    await flushPromises()
    listConversationsMock.mockClear()

    await askQuestion(wrapper, 'Câu hỏi mới')

    expect(listConversationsMock).toHaveBeenCalledTimes(1)
  })

  it('gửi câu hỏi qua IPC SendMessage thật và hiển thị câu trả lời (M-08)', async () => {
    const message: Message = { id: 2, conversationId: 9, role: 'assistant', content: 'Chào bạn!', createdAt: 'x' }
    sendMessageMock.mockResolvedValue({ message, contextUsage: { used: 100, total: 8192 } })
    const wrapper = mount(HoiDapView)

    await askQuestion(wrapper, 'Xin chào')

    expect(sendMessageMock).toHaveBeenCalledWith(0, 'Xin chào', 0)
    const bubbles = wrapper.findAll('.sora-chat-bubble')
    expect(bubbles).toHaveLength(2)
    expect(bubbles[0].text()).toContain('Xin chào')
    expect(bubbles[1].text()).toContain('Chào bạn!')
  })

  it('khối "đang xử lý" hiện ngay dưới bong bóng câu hỏi vừa gửi, không cố định ở đầu khung chat (R-07)', async () => {
    let resolveSend: (v: unknown) => void = () => {}
    sendMessageMock.mockReturnValue(new Promise((r) => { resolveSend = r }))
    const wrapper = mount(HoiDapView)

    await wrapper.find('.sora-hoi-dap__input-bar textarea').setValue('Câu hỏi đang xử lý')
    await wrapper.find('.sora-hoi-dap__input-bar [aria-label="Gửi"]').trigger('click')
    await flushPromises()
    emit(CHAT_PROCESSING_STEP, { step: 'Soạn câu trả lời', status: 'doing' })
    await flushPromises()

    const chat = wrapper.find('.sora-hoi-dap__chat')
    const children = Array.from(chat.element.children)
    const bubbleIndex = children.findIndex((el) => el.classList.contains('sora-chat-bubble'))
    const processingIndex = children.findIndex((el) => el.classList.contains('processing-steps'))
    expect(bubbleIndex).toBeGreaterThanOrEqual(0)
    expect(processingIndex).toBeGreaterThan(bubbleIndex)

    const message: Message = { id: 2, conversationId: 3, role: 'assistant', content: 'Chào bạn!', createdAt: 'x' }
    resolveSend({ message, contextUsage: { used: 1, total: 8192 } })
    await flushPromises()
  })

  it('hiện thẻ lỗi không xác định và giữ nguyên câu hỏi khi SendMessage thất bại (X-02)', async () => {
    sendMessageMock.mockRejectedValue(new Error('gọi model thất bại'))
    const wrapper = mount(HoiDapView)

    await askQuestion(wrapper, 'Câu hỏi lỗi')

    expect(wrapper.find('.sora-chat-error-card--unknown').exists()).toBe(true)
    expect(wrapper.find('.sora-chat-error-card').text()).toContain('gọi model thất bại')
    expect(wrapper.findAll('.sora-chat-bubble')).toHaveLength(1)
  })

  it('hiện thẻ lỗi mạng khi SendMessage thất bại vì mất kết nối (X-02)', async () => {
    sendMessageMock.mockRejectedValue(new Error('không kết nối được: dial tcp lỗi'))
    const wrapper = mount(HoiDapView)

    await askQuestion(wrapper, 'Câu hỏi lỗi mạng')

    expect(wrapper.find('.sora-chat-error-card--network').exists()).toBe(true)
  })

  it('bấm "Thử lại" trên thẻ lỗi → gửi lại đúng câu hỏi, không thêm bong bóng trùng (X-02)', async () => {
    sendMessageMock.mockRejectedValueOnce(new Error('không kết nối được: dial tcp lỗi'))
    const message: Message = { id: 2, conversationId: 9, role: 'assistant', content: 'Chào bạn!', createdAt: 'x' }
    sendMessageMock.mockResolvedValueOnce({ message, contextUsage: { used: 10, total: 8192 } })
    const wrapper = mount(HoiDapView)

    await askQuestion(wrapper, 'Câu hỏi lỗi mạng')
    expect(wrapper.find('.sora-chat-error-card--network').exists()).toBe(true)
    expect(wrapper.findAll('.sora-chat-bubble')).toHaveLength(1)

    await wrapper.find('.sora-chat-error-card__retry').trigger('click')
    await flushPromises()

    expect(sendMessageMock).toHaveBeenLastCalledWith(0, 'Câu hỏi lỗi mạng', 0)
    expect(wrapper.find('.sora-chat-error-card').exists()).toBe(false)
    expect(wrapper.findAll('.sora-chat-bubble')).toHaveLength(2)
  })

  it('ẩn panel "Chỉ số nổi bật" mặc định và toggle được qua nút header', async () => {
    const wrapper = mount(HoiDapView)

    expect(wrapper.find('.sora-hoi-dap__insight').exists()).toBe(false)

    const toggle = wrapper.find('.sora-hoi-dap__insight-toggle')
    await toggle.trigger('click')
    expect(wrapper.find('.sora-hoi-dap__insight').exists()).toBe(true)

    await toggle.trigger('click')
    expect(wrapper.find('.sora-hoi-dap__insight').exists()).toBe(false)
  })

  it('hiện panel "Chỉ số nổi bật" khi bấm link trong câu trả lời', async () => {
    const reply: Message = { id: 2, conversationId: 9, role: 'assistant', content: 'Chào bạn!', createdAt: 'x' }
    sendMessageMock.mockResolvedValue({ message: reply, contextUsage: { used: 1, total: 8192 } })
    const wrapper = mount(HoiDapView)
    await askQuestion(wrapper, 'Xin chào')

    expect(wrapper.find('.sora-hoi-dap__insight').exists()).toBe(false)
    await wrapper.find('.sora-hoi-dap__insight-link').trigger('click')
    expect(wrapper.find('.sora-hoi-dap__insight').exists()).toBe(true)
  })

  it('hiện overlay khi kéo file thật vào khung chat, ẩn và không phát gì khi kéo ra mà không thả', async () => {
    const wrapper = mount(HoiDapView)
    const body = wrapper.find('.sora-hoi-dap__body')

    expect(wrapper.find('.sora-drag-overlay').exists()).toBe(false)
    await body.trigger('dragenter')
    expect(wrapper.find('.sora-drag-overlay').exists()).toBe(true)

    await body.trigger('dragleave')
    expect(wrapper.find('.sora-drag-overlay').exists()).toBe(false)
  })

  it('ẩn overlay khi thả file vào khung chat', async () => {
    const wrapper = mount(HoiDapView)
    const body = wrapper.find('.sora-hoi-dap__body')
    const files = [new File(['x'], 'a.pdf'), new File(['y'], 'b.xlsx')]

    await body.trigger('dragenter')
    await body.trigger('drop', { dataTransfer: { files } })

    expect(wrapper.find('.sora-drag-overlay').exists()).toBe(false)
  })

  it('kéo-thả file thật vào khung chat → gọi UploadFile (F-06); hiển thị danh sách file đã chuyển lên AppShell, G-01', async () => {
    const wrapper = mount(HoiDapView)
    const body = wrapper.find('.sora-hoi-dap__body')
    const files = [new File(['x'], 'a.pdf')]

    await body.trigger('drop', { dataTransfer: { files } })
    expect(uploadFileMock).toHaveBeenCalledWith('a.pdf')

    emit(FILE_PARSING_STARTED, { id: 1, path: 'a.pdf', name: 'a.pdf', fileType: 'pdf', createdAt: '' })
    await wrapper.vm.$nextTick()

    expect(wrapper.find('.sora-hoi-dap__files').exists()).toBe(false)
  })

  it('bấm icon đính kèm file → mở dialog chọn file native (SelectFiles), chọn xong vẫn gọi UploadFile (F-06)', async () => {
    selectFilesMock.mockResolvedValueOnce(['/tmp/b.docx'])
    const wrapper = mount(HoiDapView)

    await wrapper.find('[aria-label="Đính kèm file"]').trigger('click')
    await flushPromises()

    expect(selectFilesMock).toHaveBeenCalled()
    expect(uploadFileMock).toHaveBeenCalledWith('/tmp/b.docx')
  })

  it('R-14: hủy/đóng hộp thoại chọn file (SelectFiles trả về mảng rỗng) → không gọi UploadFile, không lỗi, app vẫn dùng được', async () => {
    selectFilesMock.mockResolvedValueOnce([])
    const wrapper = mount(HoiDapView)

    await wrapper.find('[aria-label="Đính kèm file"]').trigger('click')
    await flushPromises()

    expect(selectFilesMock).toHaveBeenCalled()
    expect(uploadFileMock).not.toHaveBeenCalled()
    expect(wrapper.find('.sora-hoi-dap__input').exists()).toBe(true)
  })

  it('chọn file làm ngữ cảnh câu hỏi → SendMessage nhận đúng fileID đã chọn (A-05)', async () => {
    const message: Message = { id: 2, conversationId: 9, role: 'assistant', content: 'Theo file...', createdAt: 'x' }
    sendMessageMock.mockResolvedValue({ message, contextUsage: { used: 50, total: 8192 } })
    const wrapper = mount(HoiDapView)

    emit(FILE_PARSING_STARTED, { id: 5, path: 'bao-cao.docx', name: 'bao-cao.docx', fileType: 'docx', createdAt: '' })
    emit(FILE_PARSING_DONE, { file: { id: 5, path: 'bao-cao.docx', name: 'bao-cao.docx', fileType: 'docx', createdAt: '' } })
    await wrapper.vm.$nextTick()

    await wrapper.find('.sora-hoi-dap__file-context-select select').setValue('5')
    await askQuestion(wrapper, 'Doanh thu quý 4?')

    expect(sendMessageMock).toHaveBeenCalledWith(0, 'Doanh thu quý 4?', 5)
  })

  it('không chọn file nào → SendMessage nhận fileID = 0, không hiện khối bước xử lý sau khi xong (A-05)', async () => {
    const message: Message = { id: 2, conversationId: 9, role: 'assistant', content: 'Chào bạn!', createdAt: 'x' }
    sendMessageMock.mockResolvedValue({ message, contextUsage: { used: 10, total: 8192 } })
    const wrapper = mount(HoiDapView)

    await askQuestion(wrapper, 'Xin chào')

    expect(sendMessageMock).toHaveBeenCalledWith(0, 'Xin chào', 0)
    expect(wrapper.find('.processing-steps').exists()).toBe(false)
  })

  it('chưa nạp file nào → ẩn dropdown chọn file ngữ cảnh, không còn mục "chat tự do" tường minh (R-13)', () => {
    const wrapper = mount(HoiDapView)

    expect(wrapper.find('.sora-hoi-dap__file-context-select').exists()).toBe(false)
  })

  it('đã nạp 1 file xong → dropdown chỉ liệt kê file đó, không có option chat tự do (R-13)', async () => {
    const wrapper = mount(HoiDapView)

    emit(FILE_PARSING_STARTED, { id: 5, path: 'bao-cao.docx', name: 'bao-cao.docx', fileType: 'docx', createdAt: '' })
    emit(FILE_PARSING_DONE, { file: { id: 5, path: 'bao-cao.docx', name: 'bao-cao.docx', fileType: 'docx', createdAt: '' } })
    await wrapper.vm.$nextTick()

    const options = wrapper.findAll('.sora-hoi-dap__file-context-select option')
    expect(options).toHaveLength(1)
    expect(options[0].text()).toBe('bao-cao.docx')
  })

  it('dropdown header hiện đúng danh sách kết nối thật, chọn sẵn kết nối mặc định (R-02)', async () => {
    listConnectionsMock.mockResolvedValue([
      { id: 1, name: 'Claude Sonnet thật', baseUrl: '', apiKey: '', defaultModelId: '', authHeader: '', isDefault: false },
      { id: 2, name: 'LM Studio local', baseUrl: '', apiKey: '', defaultModelId: '', authHeader: '', isDefault: true },
    ])
    const wrapper = mount(HoiDapView)
    await flushPromises()

    const select = wrapper.find('.sora-hoi-dap__model-select select')
    const optionLabels = select.findAll('option').map((o) => o.text())
    expect(optionLabels).toEqual(['Claude Sonnet thật', 'LM Studio local'])
    expect(optionLabels).not.toContain('Claude Sonnet')
    expect((select.element as HTMLSelectElement).value).toBe('2')
  })

  it('chọn kết nối khác ở dropdown header gọi SetDefaultConnection đúng id (R-02)', async () => {
    listConnectionsMock.mockResolvedValue([
      { id: 1, name: 'Claude Sonnet thật', baseUrl: '', apiKey: '', defaultModelId: '', authHeader: '', isDefault: true },
      { id: 2, name: 'LM Studio local', baseUrl: '', apiKey: '', defaultModelId: '', authHeader: '', isDefault: false },
    ])
    const wrapper = mount(HoiDapView)
    await flushPromises()

    await wrapper.find('.sora-hoi-dap__model-select select').setValue('2')

    expect(setDefaultConnectionMock).toHaveBeenCalledWith(2)
  })

  it('render markdown thật cho câu trả lời AI, giữ text thuần cho câu hỏi user, và sanitize HTML nguy hiểm (R-08)', async () => {
    const reply: Message = {
      id: 2,
      conversationId: 9,
      role: 'assistant',
      content: '**Đậm** và <img src=x onerror="alert(1)">\n\n- mục 1\n- mục 2',
      createdAt: 'x',
    }
    sendMessageMock.mockResolvedValue({ message: reply, contextUsage: { used: 10, total: 8192 } })
    const wrapper = mount(HoiDapView)
    // V-05: câu hỏi không yêu cầu file .md/markdown → vẫn render inline như cũ, không ra file chip
    await askQuestion(wrapper, '**Không phải in đậm**')

    const bubbles = wrapper.findAll('.sora-chat-bubble')
    expect(bubbles[0].text()).toContain('**Không phải in đậm**')

    const assistantMarkdown = bubbles[1].find('.sora-hoi-dap__markdown')
    expect(assistantMarkdown.find('strong').exists()).toBe(true)
    expect(assistantMarkdown.find('li').exists()).toBe(true)
    expect(assistantMarkdown.html()).not.toContain('**')
    expect(assistantMarkdown.html()).not.toContain('onerror')
  })

  it('xem nội dung file dạng markdown → bong bóng chat chỉ hiện file chip, bấm chip mở panel bên phải render qua sora-markdown-preview; tải file vẫn gọi ExportMarkdownFile (V-02/V-05)', async () => {
    getOrConvertMock.mockResolvedValue('## Tiêu đề\n\n| A | B |\n|---|---|\n| 1 | 2 |')
    const wrapper = mount(HoiDapView)

    emit(FILE_PARSING_STARTED, { id: 5, path: 'bao-cao.xlsx', name: 'bao-cao.xlsx', fileType: 'xlsx', createdAt: '' })
    emit(FILE_PARSING_DONE, { file: { id: 5, path: 'bao-cao.xlsx', name: 'bao-cao.xlsx', fileType: 'xlsx', createdAt: '' } })
    await wrapper.vm.$nextTick()
    await wrapper.find('.sora-hoi-dap__file-context-select select').setValue('5')
    await askQuestion(wrapper, 'cho tôi xem nội dung file này dưới dạng markdown')

    // V-05: bong bóng chat không còn hiện nội dung đầy đủ, chỉ còn file chip
    expect(wrapper.find('.sora-hoi-dap__markdown-block').exists()).toBe(false)
    const chipTrigger = wrapper.find('.sora-hoi-dap__file-chip-trigger')
    expect(chipTrigger.exists()).toBe(true)

    await chipTrigger.trigger('click')
    const markdownBlock = wrapper.find('.sora-hoi-dap__insight .sora-hoi-dap__markdown-block')
    expect(markdownBlock.find('h2').text()).toBe('Tiêu đề')
    expect(markdownBlock.find('table').exists()).toBe(true)
    expect(markdownBlock.text()).not.toContain('##')
    expect(markdownBlock.text()).not.toContain('|')

    await wrapper.find('.sora-hoi-dap__insight-link').trigger('click')
    expect(exportMarkdownFileMock).toHaveBeenCalledWith(5, 'bao-cao.md')
  })

  it('BE trả blocks text+file (bất kể câu hỏi diễn đạt thế nào) → hiện nút Tải file .md, tải đúng nội dung của riêng block file, không lẫn đoạn dẫn (V-06/V2-03)', async () => {
    const reply: Message = {
      id: 2,
      conversationId: 9,
      role: 'assistant',
      content: 'Đây là bản tóm tắt bạn yêu cầu.',
      createdAt: 'x',
    }
    sendMessageMock.mockResolvedValue({
      message: reply,
      contextUsage: { used: 10, total: 8192 },
      generatedFile: { name: 'tom-tat.md' },
      blocks: [
        { type: 'text', content: 'Đây là bản tóm tắt bạn yêu cầu.' },
        { type: 'file', content: '## Tóm tắt\n\n| A | B |\n|---|---|\n| 1 | 2 |', filename: 'tom-tat.md' },
      ],
    })
    const wrapper = mount(HoiDapView)
    // V-06: câu hỏi không chứa từ khoá ".md"/"markdown" nào — quyết định hiện chip nay nằm ở BE
    await askQuestion(wrapper, 'làm giúp tôi 1 bản tóm tắt để tôi lưu lại')

    const bubbles = wrapper.findAll('.sora-chat-bubble')
    const links = bubbles[1].findAll('.sora-hoi-dap__insight-link')
    const downloadBtn = links.find((b) => b.text() === 'Tải file .md')
    expect(downloadBtn).toBeTruthy()

    await downloadBtn!.trigger('click')
    expect(exportMarkdownContentMock).toHaveBeenCalledWith(
      '## Tóm tắt\n\n| A | B |\n|---|---|\n| 1 | 2 |',
      'tom-tat.md',
    )
  })

  it('BE trả blocks text+file → bong bóng hiện cả đoạn dẫn lẫn file chip, bấm chip mở panel đúng nội dung file, không lẫn đoạn dẫn (V-05/V-06/V2-03)', async () => {
    const reply: Message = {
      id: 2,
      conversationId: 9,
      role: 'assistant',
      content: 'Tuyệt vời! Dưới đây là file markdown.',
      createdAt: 'x',
    }
    sendMessageMock.mockResolvedValue({
      message: reply,
      contextUsage: { used: 10, total: 8192 },
      generatedFile: { name: 'tom-tat.md' },
      blocks: [
        { type: 'text', content: 'Tuyệt vời! Dưới đây là file markdown.' },
        { type: 'file', content: '## Tóm tắt\n\nNội dung thật.', filename: 'tom-tat.md' },
      ],
    })
    const wrapper = mount(HoiDapView)
    await askQuestion(wrapper, 'tạo giúp tôi 1 bản tóm tắt')

    const bubbles = wrapper.findAll('.sora-chat-bubble')
    expect(bubbles[1].find('.sora-hoi-dap__markdown').exists()).toBe(true)
    expect(bubbles[1].text()).toContain('Tuyệt vời')
    await bubbles[1].find('.sora-hoi-dap__file-chip-trigger').trigger('click')

    const panelMarkdown = wrapper.find('.sora-hoi-dap__insight .sora-hoi-dap__markdown-block')
    expect(panelMarkdown.text()).toContain('Tóm tắt')
    expect(panelMarkdown.text()).not.toContain('Tuyệt vời')
  })

  it('BE trả nhiều block file trong cùng 1 câu trả lời → hiện đủ số chip, mỗi chip mở đúng nội dung file của nó (V2-03, SC-001)', async () => {
    const reply: Message = { id: 2, conversationId: 9, role: 'assistant', content: 'Đây là 2 file bạn cần.', createdAt: 'x' }
    sendMessageMock.mockResolvedValue({
      message: reply,
      contextUsage: { used: 10, total: 8192 },
      blocks: [
        { type: 'text', content: 'Đây là 2 file bạn cần.' },
        { type: 'file', content: 'Nội dung file A', filename: 'file-a.md' },
        { type: 'file', content: 'Nội dung file B', filename: 'file-b.md' },
      ],
    })
    const wrapper = mount(HoiDapView)
    await askQuestion(wrapper, 'tạo giúp tôi 2 file tổng hợp')

    const bubbles = wrapper.findAll('.sora-chat-bubble')
    const chips = bubbles[1].findAll('.sora-hoi-dap__file-chip-trigger')
    expect(chips).toHaveLength(2)

    await chips[1].trigger('click')
    const panelMarkdown = wrapper.find('.sora-hoi-dap__insight .sora-hoi-dap__markdown-block')
    expect(panelMarkdown.text()).toContain('Nội dung file B')
    expect(panelMarkdown.text()).not.toContain('Nội dung file A')
  })

  it('BE không báo generatedFile → dù trả lời có cú pháp markdown vẫn render inline, không hiện file chip (V-06)', async () => {
    const reply: Message = {
      id: 2,
      conversationId: 9,
      role: 'assistant',
      content: '**Kết luận**: còn 3 việc cần làm:\n\n- việc 1\n- việc 2\n- việc 3',
      createdAt: 'x',
    }
    sendMessageMock.mockResolvedValue({ message: reply, contextUsage: { used: 10, total: 8192 } })
    const wrapper = mount(HoiDapView)
    await askQuestion(wrapper, 'còn việc gì cần làm hôm nay không?')

    const bubbles = wrapper.findAll('.sora-chat-bubble')
    expect(bubbles[1].find('.sora-hoi-dap__file-chip-trigger').exists()).toBe(false)
    expect(bubbles[1].find('.sora-hoi-dap__markdown').find('strong').exists()).toBe(true)
  })

  it('câu trả lời AI text thuần không có cú pháp markdown → không hiện nút Tải file .md (V-04)', async () => {
    const reply: Message = {
      id: 2,
      conversationId: 9,
      role: 'assistant',
      content: 'Hôm nay là thứ Ba.',
      createdAt: 'x',
    }
    sendMessageMock.mockResolvedValue({ message: reply, contextUsage: { used: 10, total: 8192 } })
    const wrapper = mount(HoiDapView)
    await askQuestion(wrapper, 'hôm nay là thứ mấy?')

    const bubbles = wrapper.findAll('.sora-chat-bubble')
    const links = bubbles[1].findAll('.sora-hoi-dap__insight-link')
    expect(links.some((b) => b.text() === 'Tải file .md')).toBe(false)
  })

  it('toggle preview/mã nguồn trên panel bên phải, độc lập giữa 2 file chip (V-03/V-05)', async () => {
    getOrConvertMock.mockResolvedValue('## Tiêu đề')
    const wrapper = mount(HoiDapView)

    emit(FILE_PARSING_STARTED, { id: 5, path: 'bao-cao.xlsx', name: 'bao-cao.xlsx', fileType: 'xlsx', createdAt: '' })
    emit(FILE_PARSING_DONE, { file: { id: 5, path: 'bao-cao.xlsx', name: 'bao-cao.xlsx', fileType: 'xlsx', createdAt: '' } })
    await wrapper.vm.$nextTick()
    await wrapper.find('.sora-hoi-dap__file-context-select select').setValue('5')

    await askQuestion(wrapper, 'xem nội dung file này dưới dạng markdown')
    await askQuestion(wrapper, 'xem lại dưới dạng markdown')

    const chips = wrapper.findAll('.sora-hoi-dap__file-chip-trigger')
    expect(chips).toHaveLength(2)

    // mở chip 1, chuyển sang mã nguồn
    await chips[0].trigger('click')
    expect(wrapper.find('.sora-hoi-dap__insight .sora-hoi-dap__markdown-block').find('h2').exists()).toBe(true)
    await wrapper.findAll('.sora-hoi-dap__markdown-tabs .sora-tabs__item')[1].trigger('click')
    let block = wrapper.find('.sora-hoi-dap__insight .sora-hoi-dap__markdown-block')
    expect(block.element.tagName).toBe('PRE')
    expect(block.text()).toContain('## Tiêu đề')

    // mở chip 2 — độc lập, vẫn ở preview mặc định (không kế thừa trạng thái mã nguồn của chip 1)
    await chips[1].trigger('click')
    block = wrapper.find('.sora-hoi-dap__insight .sora-hoi-dap__markdown-block')
    expect(block.find('h2').exists()).toBe(true)

    // quay lại chip 1 — vẫn giữ đúng trạng thái mã nguồn đã chọn trước đó
    await chips[0].trigger('click')
    block = wrapper.find('.sora-hoi-dap__insight .sora-hoi-dap__markdown-block')
    expect(block.element.tagName).toBe('PRE')
  })

  it('panel file và panel chỉ số nổi bật dùng chung 1 khu vực, mở cái này tự đóng cái kia (V-05)', async () => {
    getOrConvertMock.mockResolvedValue('## Tiêu đề')
    const wrapper = mount(HoiDapView)

    emit(FILE_PARSING_STARTED, { id: 5, path: 'bao-cao.xlsx', name: 'bao-cao.xlsx', fileType: 'xlsx', createdAt: '' })
    emit(FILE_PARSING_DONE, { file: { id: 5, path: 'bao-cao.xlsx', name: 'bao-cao.xlsx', fileType: 'xlsx', createdAt: '' } })
    await wrapper.vm.$nextTick()
    await wrapper.find('.sora-hoi-dap__file-context-select select').setValue('5')
    await askQuestion(wrapper, 'xem nội dung file này dưới dạng markdown')

    await wrapper.find('.sora-hoi-dap__file-chip-trigger').trigger('click')
    expect(wrapper.find('.sora-hoi-dap__insight-title').text()).toBe('bao-cao.md')

    await askQuestion(wrapper, 'câu hỏi khác để có bong bóng cuối hiện nút chỉ số nổi bật')
    await wrapper.find('.sora-hoi-dap__insight-toggle').trigger('click')
    expect(wrapper.find('.sora-hoi-dap__insight-title').text()).toBe('Chỉ số nổi bật')
    expect(wrapper.findAll('.sora-hoi-dap__insight')).toHaveLength(1)

    await wrapper.find('.sora-hoi-dap__file-chip-trigger').trigger('click')
    expect(wrapper.find('.sora-hoi-dap__insight-title').text()).toBe('bao-cao.md')
    expect(wrapper.findAll('.sora-hoi-dap__insight')).toHaveLength(1)
  })

  it('khối markdownFile bị lỗi convert vẫn hiện trực tiếp trong bong bóng, không ẩn sau file chip (V-05)', async () => {
    getOrConvertMock.mockRejectedValue(new Error('lỗi đọc file'))
    const wrapper = mount(HoiDapView)

    emit(FILE_PARSING_STARTED, { id: 5, path: 'bao-cao.xlsx', name: 'bao-cao.xlsx', fileType: 'xlsx', createdAt: '' })
    emit(FILE_PARSING_DONE, { file: { id: 5, path: 'bao-cao.xlsx', name: 'bao-cao.xlsx', fileType: 'xlsx', createdAt: '' } })
    await wrapper.vm.$nextTick()
    await wrapper.find('.sora-hoi-dap__file-context-select select').setValue('5')
    await askQuestion(wrapper, 'xem nội dung file này dưới dạng markdown')

    expect(wrapper.find('.sora-hoi-dap__chat-error').text()).toContain('lỗi đọc file')
    expect(wrapper.find('.sora-hoi-dap__file-chip-trigger').exists()).toBe(false)
  })

  it('câu trả lời kèm crawledPage → hiện khối nội dung đã lấy từ URL, toggle preview/mã nguồn (K-06)', async () => {
    const message: Message = { id: 2, conversationId: 1, role: 'assistant', content: 'trả lời theo trang web', createdAt: 'x' }
    sendMessageMock.mockResolvedValue({
      message,
      contextUsage: { used: 10, total: 8192 },
      crawledPage: { url: 'https://example.com/bai-viet', title: 'Bài viết', content: '## Tiêu đề\n\nNội dung chính.' },
    })
    const wrapper = mount(HoiDapView)

    await askQuestion(wrapper, 'nội dung https://example.com/bai-viet nói gì?')

    const label = wrapper.find('.sora-hoi-dap__crawled-label')
    expect(label.exists()).toBe(true)
    expect(label.text()).toContain('https://example.com/bai-viet')

    const block = wrapper.find('.sora-hoi-dap__markdown-block')
    expect(block.find('h2').exists()).toBe(true)

    const tabs = wrapper.find('.sora-hoi-dap__markdown-tabs')
    await tabs.findAll('.sora-tabs__item')[1].trigger('click')
    const blockAfterToggle = wrapper.find('.sora-hoi-dap__markdown-block')
    expect(blockAfterToggle.element.tagName).toBe('PRE')
    expect(blockAfterToggle.text()).toContain('## Tiêu đề')
  })

  it('câu trả lời không có crawledPage → không hiện khối nội dung crawl (K-06)', async () => {
    const message: Message = { id: 2, conversationId: 1, role: 'assistant', content: 'chào bạn', createdAt: 'x' }
    sendMessageMock.mockResolvedValue({ message, contextUsage: { used: 5, total: 8192 } })
    const wrapper = mount(HoiDapView)

    await askQuestion(wrapper, 'xin chào')
    expect(wrapper.find('.sora-hoi-dap__crawled-label').exists()).toBe(false)
  })

  function mockScrollMetrics(el: HTMLElement, { scrollTop = 0, clientHeight = 300, scrollHeight = 300 } = {}) {
    Object.defineProperty(el, 'clientHeight', { value: clientHeight, configurable: true })
    Object.defineProperty(el, 'scrollHeight', { value: scrollHeight, configurable: true, writable: true })
    el.scrollTop = scrollTop
  }

  it('đang gần đáy khung chat → tự cuộn xuống theo từng đoạn stream mới (R-12)', async () => {
    sendMessageMock.mockImplementationOnce(async () => {
      emit(CHAT_STREAM_CHUNK, { conversationId: 0, delta: 'chào' })
      await flushPromises()
      emit(CHAT_STREAM_CHUNK, { conversationId: 0, delta: ' bạn, đây là câu trả lời dài hơn' })
      await flushPromises()
      return {
        message: { id: 2, conversationId: 1, role: 'assistant', content: 'chào bạn, đây là câu trả lời dài hơn', createdAt: 'x' },
        contextUsage: { used: 5, total: 8192 },
      }
    })
    const wrapper = mount(HoiDapView)
    const chatEl = wrapper.find('.sora-hoi-dap__chat').element as HTMLElement
    mockScrollMetrics(chatEl, { scrollTop: 300, clientHeight: 300, scrollHeight: 300 })

    await wrapper.find('.sora-hoi-dap__input-bar textarea').setValue('hỏi dài')
    await wrapper.find('.sora-hoi-dap__input-bar [aria-label="Gửi"]').trigger('click')
    // ngay sau khi chunk đầu chèn vào, giả lập nội dung khung chat cao lên (jsdom không tự tính)
    Object.defineProperty(chatEl, 'scrollHeight', { value: 500, configurable: true })
    await flushPromises()

    expect(chatEl.scrollTop).toBe(500)
  })

  it('người dùng đã cuộn lên xem tin cũ → không bị tự động kéo ngược xuống khi stream (R-12)', async () => {
    sendMessageMock.mockImplementationOnce(async () => {
      emit(CHAT_STREAM_CHUNK, { conversationId: 0, delta: 'đang trả lời...' })
      await flushPromises()
      return {
        message: { id: 2, conversationId: 1, role: 'assistant', content: 'đang trả lời...', createdAt: 'x' },
        contextUsage: { used: 5, total: 8192 },
      }
    })
    const wrapper = mount(HoiDapView)
    const chatEl = wrapper.find('.sora-hoi-dap__chat').element as HTMLElement
    // cách đáy > 80px (đang cuộn lên xem tin cũ)
    mockScrollMetrics(chatEl, { scrollTop: 0, clientHeight: 300, scrollHeight: 1000 })

    await wrapper.find('.sora-hoi-dap__input-bar textarea').setValue('hỏi gì đó')
    await wrapper.find('.sora-hoi-dap__input-bar [aria-label="Gửi"]').trigger('click')
    await flushPromises()

    expect(chatEl.scrollTop).toBe(0)
  })

  it('gửi câu hỏi đầu tiên trong phiên mới → sau khi hội thoại được tạo, tiêu đề khung chat đổi theo title vừa sinh (H-02)', async () => {
    sendMessageMock.mockResolvedValueOnce({
      message: { id: 10, conversationId: 3, role: 'assistant', content: 'trả lời', createdAt: 'x' },
      contextUsage: { used: 5, total: 8192 },
    })
    const wrapper = mount(HoiDapView)
    await flushPromises()
    expect(wrapper.find('.sora-hoi-dap__title').text()).toBe('Phiên hỏi đáp mới')

    listConversationsMock.mockResolvedValueOnce([
      { id: 3, title: 'Câu hỏi đầu tiên vừa gửi', createdAt: '', updatedAt: '' },
    ])
    await askQuestion(wrapper, 'Câu hỏi đầu tiên vừa gửi')

    expect(wrapper.find('.sora-hoi-dap__title').text()).toBe('Câu hỏi đầu tiên vừa gửi')
  })

  it('kéo handle resize panel bên phải → width đổi đúng theo chiều kéo, giữ qua lần mở panel khác trong phiên (V-07)', async () => {
    const wrapper = mount(HoiDapView)
    await flushPromises()
    await wrapper.find('.sora-hoi-dap__insight-toggle').trigger('click')

    const aside = wrapper.find('.sora-hoi-dap__insight')
    expect((aside.element as HTMLElement).style.width).toBe('300px')

    await wrapper.find('.sora-hoi-dap__insight-resize-handle').trigger('mousedown', { clientX: 500 })
    window.dispatchEvent(new MouseEvent('mousemove', { clientX: 400 }))
    await flushPromises()
    // kéo trái 100px (panel nằm bên phải) → rộng ra 100px
    expect((aside.element as HTMLElement).style.width).toBe('400px')

    window.dispatchEvent(new MouseEvent('mouseup'))
    await flushPromises()

    // đóng rồi mở lại panel khác trong cùng phiên → vẫn giữ width đã chỉnh
    await wrapper.find('.sora-hoi-dap__insight-close').trigger('click')
    await wrapper.find('.sora-hoi-dap__insight-toggle').trigger('click')
    expect((wrapper.find('.sora-hoi-dap__insight').element as HTMLElement).style.width).toBe('400px')
  })

  it('kéo handle vượt quá giới hạn → width dừng lại đúng min/max, không vượt (V-07)', async () => {
    const wrapper = mount(HoiDapView)
    await flushPromises()
    await wrapper.find('.sora-hoi-dap__insight-toggle').trigger('click')

    await wrapper.find('.sora-hoi-dap__insight-resize-handle').trigger('mousedown', { clientX: 1000 })
    // kéo mạnh sang trái (clientX giảm) → rộng ra, chặn ở max
    window.dispatchEvent(new MouseEvent('mousemove', { clientX: -4000 }))
    await flushPromises()
    expect((wrapper.find('.sora-hoi-dap__insight').element as HTMLElement).style.width).toBe('640px')

    // kéo mạnh sang phải (clientX tăng) → hẹp lại, chặn ở min
    window.dispatchEvent(new MouseEvent('mousemove', { clientX: 6000 }))
    await flushPromises()
    expect((wrapper.find('.sora-hoi-dap__insight').element as HTMLElement).style.width).toBe('240px')

    window.dispatchEvent(new MouseEvent('mouseup'))
  })

  it('PG-02: cuộn lên đầu khung chat khi còn hasMore → tự động tải thêm tin cũ hơn, nối vào đầu', async () => {
    const newMsg: Message = { id: 21, conversationId: 2, role: 'user', content: 'tin mới', createdAt: 'x' }
    getConversationMock.mockResolvedValueOnce({
      conversation: { id: 2, title: 'A', createdAt: '', updatedAt: '' },
      messages: [newMsg],
      hasMore: true,
    })
    const wrapper = mount(HoiDapView)
    await flushPromises()
    useConversationHistory().openFromHistory(2)
    await flushPromises()

    const oldMsg: Message = { id: 10, conversationId: 2, role: 'user', content: 'tin cũ', createdAt: 'x' }
    getConversationMock.mockResolvedValueOnce({
      conversation: { id: 2, title: 'A', createdAt: '', updatedAt: '' },
      messages: [oldMsg],
      hasMore: false,
    })

    await wrapper.find('.sora-hoi-dap__chat').trigger('scroll')
    await flushPromises()

    expect(getConversationMock).toHaveBeenLastCalledWith(2, 21, 20)
    expect(wrapper.text()).toContain('tin cũ')
  })

  it('PG-02: cuộn lên đầu khung chat khi hasMore=false → không gọi tải thêm', async () => {
    getConversationMock.mockResolvedValueOnce({
      conversation: { id: 2, title: 'A', createdAt: '', updatedAt: '' },
      messages: [{ id: 21, conversationId: 2, role: 'user', content: 'tin', createdAt: 'x' } as Message],
      hasMore: false,
    })
    const wrapper = mount(HoiDapView)
    await flushPromises()
    useConversationHistory().openFromHistory(2)
    await flushPromises()
    getConversationMock.mockClear()

    await wrapper.find('.sora-hoi-dap__chat').trigger('scroll')
    await flushPromises()

    expect(getConversationMock).not.toHaveBeenCalled()
  })

  it('PG-02: hiện loading state trong lúc mở 1 hội thoại, ẩn khung chat cho tới khi tải xong', async () => {
    let resolveFn!: (v: Awaited<ReturnType<typeof getConversationMock>>) => void
    getConversationMock.mockReturnValueOnce(new Promise((resolve) => { resolveFn = resolve }))
    const wrapper = mount(HoiDapView)
    await flushPromises()

    useConversationHistory().openFromHistory(2)
    await flushPromises()

    expect(wrapper.find('.sora-hoi-dap__chat-loading').exists()).toBe(true)
    expect(wrapper.find('.sora-hoi-dap__chat').exists()).toBe(false)

    resolveFn({ conversation: { id: 2, title: 'A', createdAt: '', updatedAt: '' }, messages: [], hasMore: false })
    await flushPromises()

    expect(wrapper.find('.sora-hoi-dap__chat-loading').exists()).toBe(false)
    expect(wrapper.find('.sora-hoi-dap__chat').exists()).toBe(true)
  })
})
