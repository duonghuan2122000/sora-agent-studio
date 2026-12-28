import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import CaiDatView from './CaiDatView.vue'
import type { ModelConnection } from '../shared/types'

const sample: ModelConnection[] = [
  {
    id: 1,
    name: 'Claude',
    baseUrl: 'https://api.anthropic.com/v1',
    apiKey: 'k',
    defaultModelId: 'claude-sonnet-5',
    authHeader: 'bearer',
    isDefault: true,
  },
]

vi.mock('../../wailsjs/go/main/App', () => ({
  ListConnections: vi.fn(async () => sample),
  SaveConnection: vi.fn(async (c: ModelConnection) => ({ ...c, id: c.id || 2 })),
  DeleteConnection: vi.fn(async () => {}),
  SetDefaultConnection: vi.fn(async () => {}),
  TestConnection: vi.fn(async () => ({ ok: true, message: 'Kết nối thành công' })),
}))

describe('CaiDatView — tab Model & Provider (S-03, IPC thật)', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('tải danh sách kết nối từ IPC và hiển thị thay vì mock', async () => {
    const wrapper = mount(CaiDatView)
    await flushPromises()

    expect(wrapper.findAll('.sora-connection-card')).toHaveLength(1)
    expect(wrapper.find('.sora-connection-card__name').text()).toBe('Claude')
  })

  it('thêm kết nối mới gọi SaveConnection rồi tải lại danh sách', async () => {
    const { SaveConnection, ListConnections } = await import('../../wailsjs/go/main/App')
    const wrapper = mount(CaiDatView)
    await flushPromises()

    await wrapper.find('input[placeholder*="Claude production"]').setValue('OpenAI')
    await wrapper.find('input[placeholder*="api.openai.com"]').setValue('https://api.openai.com/v1')
    await wrapper.findAll('button').find((b) => b.text() === 'Lưu kết nối')?.trigger('click')
    await flushPromises()

    expect(SaveConnection).toHaveBeenCalledWith(expect.objectContaining({ name: 'OpenAI' }))
    expect(ListConnections).toHaveBeenCalledTimes(2)
  })

  it('xoá kết nối gọi DeleteConnection', async () => {
    const { DeleteConnection } = await import('../../wailsjs/go/main/App')
    const wrapper = mount(CaiDatView)
    await flushPromises()

    await wrapper.find('button[aria-label="Xoá kết nối"]').trigger('click')
    await flushPromises()

    expect(DeleteConnection).toHaveBeenCalledWith(1)
  })

  it('kiểm tra kết nối (S-04) gọi TestConnection và hiển thị kết quả dưới nút', async () => {
    const { TestConnection } = await import('../../wailsjs/go/main/App')
    const wrapper = mount(CaiDatView)
    await flushPromises()

    await wrapper.find('input[placeholder*="api.openai.com"]').setValue('https://api.openai.com/v1')
    await wrapper.findAll('button').find((b) => b.text().includes('Kiểm tra kết nối'))?.trigger('click')
    await flushPromises()

    expect(TestConnection).toHaveBeenCalledWith(expect.objectContaining({ baseUrl: 'https://api.openai.com/v1' }))
    expect(wrapper.find('.sora-cai-dat__test-result').text()).toBe('Kết nối thành công')
  })
})
