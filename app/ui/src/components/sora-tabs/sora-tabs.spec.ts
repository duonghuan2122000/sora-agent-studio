import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import SoraTabs from './sora-tabs.vue'

describe('sora-tabs', () => {
  const items = [
    { key: 'a', label: 'A' },
    { key: 'b', label: 'B' },
  ]

  it('emits update:activeKey khi chuyển tab', async () => {
    const wrapper = mount(SoraTabs, {
      props: { items, activeKey: 'a' },
    })

    await wrapper.findAll('.sora-tabs__item')[1].trigger('click')

    expect(wrapper.emitted('update:activeKey')).toEqual([['b']])
  })

  it('đánh dấu tab đang active theo prop activeKey', () => {
    const wrapper = mount(SoraTabs, {
      props: { items, activeKey: 'b' },
    })

    const tabs = wrapper.findAll('.sora-tabs__item')
    expect(tabs[0].classes()).not.toContain('sora-tabs__item--active')
    expect(tabs[1].classes()).toContain('sora-tabs__item--active')
  })
})
