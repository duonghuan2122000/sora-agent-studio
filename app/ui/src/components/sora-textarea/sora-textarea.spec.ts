import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import SoraTextarea from './sora-textarea.vue'

describe('SoraTextarea', () => {
  it('renders label and modelValue', () => {
    const wrapper = mount(SoraTextarea, { props: { label: 'Mô tả', modelValue: 'abc' } })
    expect(wrapper.text()).toContain('Mô tả')
    expect(wrapper.find('textarea').element.value).toBe('abc')
  })

  it('emits update:modelValue khi gõ', async () => {
    const wrapper = mount(SoraTextarea, { props: { modelValue: '' } })
    await wrapper.find('textarea').setValue('xyz')
    expect(wrapper.emitted('update:modelValue')).toEqual([['xyz']])
  })

  it('hiển thị trạng thái lỗi', () => {
    const wrapper = mount(SoraTextarea, { props: { error: 'Sai định dạng' } })
    expect(wrapper.classes()).toContain('sora-field--error')
    expect(wrapper.text()).toContain('Sai định dạng')
  })
})
