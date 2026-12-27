import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import SoraButton from './sora-button.vue'

describe('SoraButton', () => {
  it.each(['primary', 'secondary', 'ghost', 'danger'] as const)(
    'renders variant class for %s',
    (variant) => {
      const wrapper = mount(SoraButton, { props: { variant }, slots: { default: 'Click' } })
      expect(wrapper.classes()).toContain(`sora-button--${variant}`)
      expect(wrapper.text()).toBe('Click')
    },
  )

  it('defaults to primary variant', () => {
    const wrapper = mount(SoraButton)
    expect(wrapper.classes()).toContain('sora-button--primary')
  })

  it('renders disabled state', () => {
    const wrapper = mount(SoraButton, { props: { disabled: true } })
    expect(wrapper.classes()).toContain('sora-button--disabled')
    expect(wrapper.attributes('disabled')).toBeDefined()
  })

  it('renders icon-only without label slot', () => {
    const wrapper = mount(SoraButton, {
      props: { iconOnly: true },
      slots: { icon: '<svg />', default: 'Hidden label' },
    })
    expect(wrapper.classes()).toContain('sora-button--icon-only')
    expect(wrapper.text()).not.toContain('Hidden label')
  })
})
