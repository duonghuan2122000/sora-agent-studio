import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import SoraTag from './sora-tag.vue'

describe('SoraTag', () => {
  it.each(['default', 'success', 'warning', 'danger', 'neutral'] as const)(
    'renders tone class for %s',
    (tone) => {
      const wrapper = mount(SoraTag, { props: { tone }, slots: { default: 'Nhãn' } })
      expect(wrapper.classes()).toContain(`sora-tag--${tone}`)
      expect(wrapper.text()).toBe('Nhãn')
    },
  )

  it('defaults to default tone', () => {
    const wrapper = mount(SoraTag)
    expect(wrapper.classes()).toContain('sora-tag--default')
  })
})
