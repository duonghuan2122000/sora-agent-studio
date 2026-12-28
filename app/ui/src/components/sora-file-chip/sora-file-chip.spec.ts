import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import SoraFileChip from './sora-file-chip.vue'

describe('SoraFileChip', () => {
  it('renders name, size and ext', () => {
    const wrapper = mount(SoraFileChip, {
      props: { name: 'hop-dong-thue.pdf', sizeLabel: '1.2 MB', ext: 'pdf' },
    })
    expect(wrapper.text()).toContain('hop-dong-thue.pdf')
    expect(wrapper.text()).toContain('1.2 MB')
    expect(wrapper.find('.sora-file-chip__icon').classes()).toContain('sora-file-chip__icon--pdf')
  })

  it('emits remove when remove button clicked', async () => {
    const wrapper = mount(SoraFileChip, { props: { name: 'a.docx' } })
    await wrapper.find('.sora-file-chip__remove').trigger('click')
    expect(wrapper.emitted('remove')).toHaveLength(1)
  })

  it('hides remove button when removable is false', () => {
    const wrapper = mount(SoraFileChip, { props: { name: 'a.docx', removable: false } })
    expect(wrapper.find('.sora-file-chip__remove').exists()).toBe(false)
  })
})
