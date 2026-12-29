import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import SoraUpdateBanner from './sora-update-banner.vue'

describe('SoraUpdateBanner', () => {
  it('renders version message', () => {
    const wrapper = mount(SoraUpdateBanner, {
      props: { version: '2.0.0', downloadUrl: 'https://example.com/binary' },
    })
    expect(wrapper.text()).toContain('Có bản cập nhật mới v2.0.0')
  })

  it('emits close when clicking close button', async () => {
    const wrapper = mount(SoraUpdateBanner, {
      props: { version: '2.0.0', downloadUrl: 'https://example.com/binary' },
    })
    await wrapper.find('[aria-label="Đóng"]').trigger('click')
    expect(wrapper.emitted('close')).toBeTruthy()
  })
})
