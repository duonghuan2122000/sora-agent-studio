import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import HoiDapView from './HoiDapView.vue'
import { FILE_PARSING_STARTED } from '../shared/events'

const { uploadFileMock, listeners } = vi.hoisted(() => ({
  uploadFileMock: vi.fn(async () => ({ id: 1, path: '', name: '', fileType: '', createdAt: '' })),
  listeners: {} as Record<string, ((...args: unknown[]) => void)[]>,
}))

vi.mock('../../wailsjs/runtime/runtime', () => ({
  EventsOn: vi.fn((event: string, cb: (...args: unknown[]) => void) => {
    listeners[event] = listeners[event] ?? []
    listeners[event].push(cb)
    return () => {
      listeners[event] = (listeners[event] ?? []).filter((f) => f !== cb)
    }
  }),
}))

vi.mock('../../wailsjs/go/main/App', () => ({
  UploadFile: uploadFileMock,
}))

function emit(event: string, payload: unknown) {
  for (const cb of listeners[event] ?? []) cb(payload)
}

describe('HoiDapView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    for (const k of Object.keys(listeners)) delete listeners[k]
  })

  it('renders sidebar (new session, files, history, user), header and chat + input bar — không còn file mock (F-06)', () => {
    const wrapper = mount(HoiDapView)

    expect(wrapper.find('.sora-hoi-dap__new-session').exists()).toBe(true)
    expect(wrapper.find('.sora-hoi-dap__files').text()).not.toContain('bao-cao-q4.xlsx')
    expect(wrapper.findAll('.sora-hoi-dap__history-item')).toHaveLength(4)
    expect(wrapper.find('.sora-hoi-dap__user-name').text()).toBe('Dương Huấn')

    expect(wrapper.find('.sora-hoi-dap__title').text()).toBe('Tóm tắt báo cáo Q4')
    expect(wrapper.find('.sora-hoi-dap__model-select select').exists()).toBe(true)

    expect(wrapper.findAll('.sora-chat-bubble').length).toBeGreaterThan(0)
    expect(wrapper.find('.sora-hoi-dap__input-bar textarea').exists()).toBe(true)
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
    const wrapper = mount(HoiDapView)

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

  it('kéo-thả file thật vào khung chat → gọi UploadFile và file lên sidebar với trạng thái từ event (F-06)', async () => {
    const wrapper = mount(HoiDapView)
    const body = wrapper.find('.sora-hoi-dap__body')
    const files = [new File(['x'], 'a.pdf')]

    await body.trigger('drop', { dataTransfer: { files } })
    expect(uploadFileMock).toHaveBeenCalledWith('a.pdf')

    emit(FILE_PARSING_STARTED, { id: 1, path: 'a.pdf', name: 'a.pdf', fileType: 'pdf', createdAt: '' })
    await wrapper.vm.$nextTick()

    expect(wrapper.find('.sora-hoi-dap__files').text()).toContain('a.pdf')
    expect(wrapper.find('.sora-hoi-dap__files').text()).toContain('Đang xử lý...')
  })

  it('chọn file qua hộp thoại chọn file (nút đính kèm) → cũng gọi UploadFile (F-06)', async () => {
    const wrapper = mount(HoiDapView)
    const input = wrapper.find('.sora-hoi-dap__file-input')
    const file = new File(['x'], 'b.docx')

    Object.defineProperty(input.element, 'files', { value: [file] })
    await input.trigger('change')

    expect(uploadFileMock).toHaveBeenCalledWith('b.docx')
  })
})
