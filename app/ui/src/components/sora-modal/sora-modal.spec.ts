import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import SoraModal from './sora-modal.vue'

describe('SoraModal', () => {
  it('renders nothing when open is false', () => {
    const wrapper = mount(SoraModal, { props: { open: false } })
    expect(wrapper.find('.sora-modal').exists()).toBe(false)
  })

  it('renders dialog and slots when open is true', () => {
    const wrapper = mount(SoraModal, {
      props: { open: true },
      slots: { header: 'Xoá hội thoại này?', body: 'Nội dung', footer: 'Huỷ/Xoá' },
    })
    expect(wrapper.find('.sora-modal').exists()).toBe(true)
    expect(wrapper.text()).toContain('Xoá hội thoại này?')
    expect(wrapper.text()).toContain('Nội dung')
    expect(wrapper.text()).toContain('Huỷ/Xoá')
  })

  it('emits close when backdrop is clicked', async () => {
    const wrapper = mount(SoraModal, { props: { open: true } })
    await wrapper.find('.sora-modal__backdrop').trigger('click')
    expect(wrapper.emitted('close')).toHaveLength(1)
  })

  it('emits close when close button is clicked', async () => {
    const wrapper = mount(SoraModal, { props: { open: true } })
    await wrapper.find('.sora-modal__close').trigger('click')
    expect(wrapper.emitted('close')).toHaveLength(1)
  })
})
