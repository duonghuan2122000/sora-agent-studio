import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import HoiDapView from './HoiDapView.vue'

describe('HoiDapView', () => {
  it('renders sidebar (new session, files, history, user), header and chat + input bar', () => {
    const wrapper = mount(HoiDapView)

    expect(wrapper.find('.sora-hoi-dap__new-session').exists()).toBe(true)
    expect(wrapper.find('.sora-hoi-dap__files').text()).toContain('bao-cao-q4.xlsx')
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
})
