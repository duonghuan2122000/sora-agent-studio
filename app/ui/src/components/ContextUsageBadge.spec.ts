import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import ContextUsageBadge from './ContextUsageBadge.vue'

describe('ContextUsageBadge', () => {
  it('tính % đúng từ used/total', () => {
    const wrapper = mount(ContextUsageBadge, { props: { used: 2500, total: 10000 } })
    expect((wrapper.find('.sora-progress__bar').element as HTMLElement).style.width).toBe('25%')
    expect(wrapper.text()).toContain('2,500/10,000 token')
  })

  it('làm tròn % và không vượt quá 100', () => {
    const wrapper = mount(ContextUsageBadge, { props: { used: 9999, total: 10000 } })
    expect((wrapper.find('.sora-progress__bar').element as HTMLElement).style.width).toBe('100%')
  })

  it('total = 0 → 0% thay vì NaN', () => {
    const wrapper = mount(ContextUsageBadge, { props: { used: 0, total: 0 } })
    expect((wrapper.find('.sora-progress__bar').element as HTMLElement).style.width).toBe('0%')
  })
})
