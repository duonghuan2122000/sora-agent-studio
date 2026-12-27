import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import SoraSelect from './sora-select.vue'

const options = [
  { value: 'sonnet', label: 'Model: Claude Sonnet' },
  { value: 'haiku', label: 'Model: Claude Haiku' },
]

describe('SoraSelect', () => {
  it('renders label and options', () => {
    const wrapper = mount(SoraSelect, { props: { label: 'Model', modelValue: 'sonnet', options } })
    expect(wrapper.text()).toContain('Model')
    expect(wrapper.findAll('option')).toHaveLength(2)
    expect(wrapper.find('select').element.value).toBe('sonnet')
  })

  it('emits update:modelValue khi chọn', async () => {
    const wrapper = mount(SoraSelect, { props: { modelValue: 'sonnet', options } })
    await wrapper.find('select').setValue('haiku')
    expect(wrapper.emitted('update:modelValue')).toEqual([['haiku']])
  })

  it('hiển thị trạng thái lỗi', () => {
    const wrapper = mount(SoraSelect, { props: { error: 'Bắt buộc chọn', options } })
    expect(wrapper.classes()).toContain('sora-field--error')
    expect(wrapper.text()).toContain('Bắt buộc chọn')
  })
})
