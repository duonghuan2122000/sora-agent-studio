import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import SoraDragOverlay from './sora-drag-overlay.vue'

describe('SoraDragOverlay', () => {
  it('renders default hint text', () => {
    const wrapper = mount(SoraDragOverlay)
    expect(wrapper.find('.sora-drag-overlay').exists()).toBe(true)
    expect(wrapper.text()).toContain('Thả file vào đây')
  })

  it('renders custom hint text', () => {
    const wrapper = mount(SoraDragOverlay, { props: { hint: 'Thả vào đây đi' } })
    expect(wrapper.text()).toContain('Thả vào đây đi')
  })
})
