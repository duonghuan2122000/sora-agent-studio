import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import SoraAvatar from './sora-avatar.vue'

describe('SoraAvatar', () => {
  it('renders initials when no src is given', () => {
    const wrapper = mount(SoraAvatar, { props: { initials: 'AI' } })
    expect(wrapper.text()).toBe('AI')
    expect(wrapper.find('img').exists()).toBe(false)
  })

  it('renders image when src is given', () => {
    const wrapper = mount(SoraAvatar, { props: { src: 'avatar.png' } })
    expect(wrapper.find('img').attributes('src')).toBe('avatar.png')
  })
})
