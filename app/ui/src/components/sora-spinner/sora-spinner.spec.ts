import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import SoraSpinner from './sora-spinner.vue'

describe('SoraSpinner', () => {
  it('renders with status role', () => {
    const wrapper = mount(SoraSpinner)
    expect(wrapper.classes()).toContain('sora-spinner')
    expect(wrapper.attributes('role')).toBe('status')
  })
})
