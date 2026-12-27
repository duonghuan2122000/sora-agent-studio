import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import SoraDropzone from './sora-dropzone.vue'

function makeFile(name: string): File {
  return new File(['x'], name)
}

describe('SoraDropzone', () => {
  it('emits drop with files payload from DataTransfer', async () => {
    const wrapper = mount(SoraDropzone)
    const files = [makeFile('a.pdf'), makeFile('b.docx')]
    await wrapper.find('.sora-dropzone').trigger('drop', {
      dataTransfer: { files },
    })
    const emitted = wrapper.emitted('drop')
    expect(emitted).toHaveLength(1)
    expect(emitted?.[0][0]).toEqual(files)
  })

  it('emits files-selected with files payload from file input change', async () => {
    const wrapper = mount(SoraDropzone)
    const files = [makeFile('c.xlsx')]
    const input = wrapper.find('.sora-dropzone__input')
    Object.defineProperty(input.element, 'files', { value: files })
    await input.trigger('change')
    const emitted = wrapper.emitted('files-selected')
    expect(emitted).toHaveLength(1)
    expect(emitted?.[0][0]).toEqual(files)
  })

  it('renders custom hint text', () => {
    const wrapper = mount(SoraDropzone, { props: { hint: 'Thả file vào đây' } })
    expect(wrapper.text()).toContain('Thả file vào đây')
  })
})
