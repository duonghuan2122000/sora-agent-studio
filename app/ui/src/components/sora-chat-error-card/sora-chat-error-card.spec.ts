import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import SoraChatErrorCard from './sora-chat-error-card.vue'

describe('SoraChatErrorCard', () => {
  it('renders network error card', () => {
    const wrapper = mount(SoraChatErrorCard, { props: { kind: 'network' } })
    expect(wrapper.classes()).toContain('sora-chat-error-card--network')
    expect(wrapper.text()).toContain('Lỗi kết nối mạng')
    expect(wrapper.text()).toContain('kiểm tra đường truyền mạng')
    expect(wrapper.find('.sora-chat-error-card__detail').exists()).toBe(false)
  })

  it('renders unknown error card with detail link and default error code', () => {
    const wrapper = mount(SoraChatErrorCard, { props: { kind: 'unknown' } })
    expect(wrapper.classes()).toContain('sora-chat-error-card--unknown')
    expect(wrapper.text()).toContain('Đã xảy ra lỗi không xác định')
    expect(wrapper.text()).toContain('ERR_AGENT_0x7F')
    expect(wrapper.find('.sora-chat-error-card__detail').exists()).toBe(true)
  })

  it('emits retry when clicking the retry button', async () => {
    const wrapper = mount(SoraChatErrorCard, { props: { kind: 'network' } })
    await wrapper.find('.sora-chat-error-card__retry').trigger('click')
    expect(wrapper.emitted('retry')).toHaveLength(1)
  })

  it('emits view-detail when clicking the detail link on unknown card', async () => {
    const wrapper = mount(SoraChatErrorCard, { props: { kind: 'unknown' } })
    await wrapper.find('.sora-chat-error-card__detail').trigger('click')
    expect(wrapper.emitted('view-detail')).toHaveLength(1)
  })

  it('allows overriding the message and error code', () => {
    const wrapper = mount(SoraChatErrorCard, {
      props: { kind: 'unknown', message: 'Lỗi tuỳ chỉnh', errorCode: 'ERR_X' },
    })
    expect(wrapper.text()).toContain('Lỗi tuỳ chỉnh')
    expect(wrapper.text()).not.toContain('ERR_AGENT_0x7F')
  })
})
