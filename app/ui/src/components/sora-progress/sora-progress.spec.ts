import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import SoraProgress from './sora-progress.vue'

describe('SoraProgress', () => {
  it('renders bar width from percent', () => {
    const wrapper = mount(SoraProgress, { props: { percent: 64 } })
    expect((wrapper.find('.sora-progress__bar').element as HTMLElement).style.width).toBe('64%')
  })

  it('renders label and value when label is set', () => {
    const wrapper = mount(SoraProgress, { props: { percent: 64, label: 'Đang convert file...' } })
    expect(wrapper.text()).toContain('Đang convert file...')
    expect(wrapper.text()).toContain('64%')
  })

  it('omits label row when label is empty', () => {
    const wrapper = mount(SoraProgress, { props: { percent: 10 } })
    expect(wrapper.find('.sora-progress__row').exists()).toBe(false)
  })
})
