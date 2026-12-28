import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import HoiDapView from './HoiDapView.vue'
import type { Message } from '../shared/types'

const sendMessageMock = vi.fn()

vi.mock('../../wailsjs/go/main/App', () => ({
  SendMessage: (...args: unknown[]) => sendMessageMock(...args),
}))

async function askQuestion(wrapper: ReturnType<typeof mount>, text: string) {
  await wrapper.find('.sora-hoi-dap__input-bar textarea').setValue(text)
  await wrapper.find('.sora-hoi-dap__input-bar [aria-label="Gửi"]').trigger('click')
  await flushPromises()
}

describe('HoiDapView', () => {
  beforeEach(() => {
    sendMessageMock.mockReset()
  })

  it('renders sidebar (new session, files, history, user), header and input bar', () => {
    const wrapper = mount(HoiDapView)

    expect(wrapper.find('.sora-hoi-dap__new-session').exists()).toBe(true)
    expect(wrapper.find('.sora-hoi-dap__files').text()).toContain('bao-cao-q4.xlsx')
    expect(wrapper.findAll('.sora-hoi-dap__history-item')).toHaveLength(4)
    expect(wrapper.find('.sora-hoi-dap__user-name').text()).toBe('Dương Huấn')

    expect(wrapper.find('.sora-hoi-dap__title').text()).toBe('Tóm tắt báo cáo Q4')
    expect(wrapper.find('.sora-hoi-dap__model-select select').exists()).toBe(true)

    expect(wrapper.find('.sora-hoi-dap__input-bar textarea').exists()).toBe(true)
  })

  it('gửi câu hỏi qua IPC SendMessage thật và hiển thị câu trả lời (M-08)', async () => {
    const reply: Message = { id: 2, conversationId: 9, role: 'assistant', content: 'Chào bạn!', createdAt: 'x' }
    sendMessageMock.mockResolvedValue(reply)
    const wrapper = mount(HoiDapView)

    await askQuestion(wrapper, 'Xin chào')

    expect(sendMessageMock).toHaveBeenCalledWith(0, 'Xin chào')
    const bubbles = wrapper.findAll('.sora-chat-bubble')
    expect(bubbles).toHaveLength(2)
    expect(bubbles[0].text()).toContain('Xin chào')
    expect(bubbles[1].text()).toContain('Chào bạn!')
  })

  it('hiện lỗi và giữ nguyên câu hỏi khi SendMessage thất bại', async () => {
    sendMessageMock.mockRejectedValue(new Error('gọi model thất bại'))
    const wrapper = mount(HoiDapView)

    await askQuestion(wrapper, 'Câu hỏi lỗi')

    expect(wrapper.find('.sora-hoi-dap__chat-error').text()).toBe('gọi model thất bại')
    expect(wrapper.findAll('.sora-chat-bubble')).toHaveLength(1)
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
    sendMessageMock.mockResolvedValue(reply)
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
})
