import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import SoraMarkdownPreview from './sora-markdown-preview.vue'

describe('SoraMarkdownPreview', () => {
  it('renders heading', () => {
    const wrapper = mount(SoraMarkdownPreview, { props: { source: '# Tiêu đề' } })
    expect(wrapper.find('h1').text()).toBe('Tiêu đề')
  })

  it('renders bold text', () => {
    const wrapper = mount(SoraMarkdownPreview, { props: { source: '**đậm**' } })
    expect(wrapper.find('strong').text()).toBe('đậm')
  })

  it('renders list', () => {
    const wrapper = mount(SoraMarkdownPreview, { props: { source: '- a\n- b' } })
    expect(wrapper.findAll('li')).toHaveLength(2)
  })

  it('renders GFM table', () => {
    const wrapper = mount(SoraMarkdownPreview, {
      props: { source: '| A | B |\n|---|---|\n| 1 | 2 |' },
    })
    expect(wrapper.find('table').exists()).toBe(true)
    expect(wrapper.findAll('td')).toHaveLength(2)
  })

  it('sanitizes script tag', () => {
    const wrapper = mount(SoraMarkdownPreview, {
      props: { source: '<script>alert(1)</script>Xin chào' },
    })
    expect(wrapper.html()).not.toContain('<script')
    expect(wrapper.text()).toContain('Xin chào')
  })

  it('sanitizes onerror attribute', () => {
    const wrapper = mount(SoraMarkdownPreview, {
      props: { source: '<img src=x onerror="alert(1)">' },
    })
    expect(wrapper.html()).not.toContain('onerror')
  })

  it('renders empty source without error', () => {
    const wrapper = mount(SoraMarkdownPreview, { props: { source: '' } })
    expect(wrapper.find('.sora-markdown-preview').exists()).toBe(true)
  })
})
