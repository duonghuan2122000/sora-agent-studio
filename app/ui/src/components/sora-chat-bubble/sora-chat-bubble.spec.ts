import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import SoraChatBubble from './sora-chat-bubble.vue'

describe('SoraChatBubble', () => {
  it.each(['user', 'assistant'] as const)('renders class for role %s', (role) => {
    const wrapper = mount(SoraChatBubble, { props: { role }, slots: { default: 'Hello' } })
    expect(wrapper.classes()).toContain(`sora-chat-bubble--${role}`)
    expect(wrapper.text()).toBe('Hello')
  })
})
