import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import SoraInput from './sora-input.vue'

describe('SoraInput', () => {
  it('renders label and modelValue', () => {
    const wrapper = mount(SoraInput, { props: { label: 'Tên', modelValue: 'abc' } })
    expect(wrapper.text()).toContain('Tên')
    expect(wrapper.find('input').element.value).toBe('abc')
  })

  it('emits update:modelValue khi gõ', async () => {
    const wrapper = mount(SoraInput, { props: { modelValue: '' } })
    await wrapper.find('input').setValue('xyz')
    expect(wrapper.emitted('update:modelValue')).toEqual([['xyz']])
  })

  it('hiển thị trạng thái lỗi', () => {
    const wrapper = mount(SoraInput, { props: { error: 'Sai định dạng' } })
    expect(wrapper.classes()).toContain('sora-field--error')
    expect(wrapper.text()).toContain('Sai định dạng')
  })
})
