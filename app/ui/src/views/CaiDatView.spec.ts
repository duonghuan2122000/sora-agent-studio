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
    availableModels: [{ id: 'claude-sonnet-5', displayName: 'claude-sonnet-5' }],
  },
]

const settingsStore: Record<string, string> = { system_prompt: '', user_prompt_default: 'Mặc định của tôi' }

vi.mock('../../bindings/sora-agent-studio/core/app', () => ({
  ListConnections: vi.fn(async () => sample),
  SaveConnection: vi.fn(async (c: ModelConnection) => ({ ...c, id: c.id || 2 })),
  DeleteConnection: vi.fn(async () => {}),
  SetDefaultConnection: vi.fn(async () => {}),
  TestConnection: vi.fn(async () => ({ ok: true, message: 'Kết nối thành công' })),
  ListRemoteModels: vi.fn(async () => []),
  GetSetting: vi.fn(async (key: string) => settingsStore[key] ?? ''),
  SaveSetting: vi.fn(async (key: string, value: string) => {
    settingsStore[key] = value
  }),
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
    const { SaveConnection, ListConnections } = await import('../../bindings/sora-agent-studio/core/app')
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
    const { DeleteConnection } = await import('../../bindings/sora-agent-studio/core/app')
    const wrapper = mount(CaiDatView)
    await flushPromises()

    await wrapper.find('button[aria-label="Xoá kết nối"]').trigger('click')
    await flushPromises()

    expect(DeleteConnection).toHaveBeenCalledWith(1)
  })

  it('kiểm tra kết nối (S-04) gọi TestConnection và hiển thị kết quả dưới nút', async () => {
    const { TestConnection } = await import('../../bindings/sora-agent-studio/core/app')
    const wrapper = mount(CaiDatView)
    await flushPromises()

    await wrapper.find('input[placeholder*="api.openai.com"]').setValue('https://api.openai.com/v1')
    await wrapper.findAll('button').find((b) => b.text().includes('Kiểm tra kết nối'))?.trigger('click')
    await flushPromises()

    expect(TestConnection).toHaveBeenCalledWith(expect.objectContaining({ baseUrl: 'https://api.openai.com/v1' }))
    expect(wrapper.find('.sora-cai-dat__test-result').text()).toBe('Kết nối thành công')
  })

  it('R-06: sửa kết nối đã lưu hiển thị lại bảng model đã tải mà không cần gọi ListRemoteModels', async () => {
    const { ListRemoteModels } = await import('../../bindings/sora-agent-studio/core/app')
    const wrapper = mount(CaiDatView)
    await flushPromises()

    await wrapper.findAll('button').find((b) => b.text() === 'Sửa')?.trigger('click')
    await flushPromises()

    expect(ListRemoteModels).not.toHaveBeenCalled()
    const rows = wrapper.findAll('.sora-model-table tbody tr')
    expect(rows).toHaveLength(1)
    expect(wrapper.find('.sora-model-table__id').text()).toBe('claude-sonnet-5')
  })
})

describe('CaiDatView — tab Prompt & Instruction (S-07, IPC thật)', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    settingsStore.system_prompt = ''
    settingsStore.user_prompt_default = 'Mặc định của tôi'
  })

  async function openPromptTab() {
    const wrapper = mount(CaiDatView)
    await flushPromises()
    await wrapper.findAll('button').find((b) => b.text() === 'Prompt & Instruction')?.trigger('click')
    await flushPromises()
    return wrapper
  }

  it('tải system prompt (mặc định khi DB rỗng) và user prompt mặc định từ IPC', async () => {
    const wrapper = await openPromptTab()

    const textareas = wrapper.findAll('textarea')
    expect(textareas[0].element.value).toContain('Sora Agent Studio')
    expect(textareas[1].element.value).toBe('Mặc định của tôi')
  })

  it('sửa và lưu gọi SaveSetting cho cả hai key rồi hiển thị "Đã lưu"', async () => {
    const { SaveSetting } = await import('../../bindings/sora-agent-studio/core/app')
    const wrapper = await openPromptTab()

    await wrapper.findAll('textarea')[1].setValue('Hướng dẫn mới')
    await wrapper.findAll('button').find((b) => b.text() === 'Lưu thay đổi')?.trigger('click')
    await flushPromises()

    expect(SaveSetting).toHaveBeenCalledWith('system_prompt', expect.any(String))
    expect(SaveSetting).toHaveBeenCalledWith('user_prompt_default', 'Hướng dẫn mới')
    expect(wrapper.find('.sora-cai-dat__test-result').text()).toBe('Đã lưu.')
  })

  it('nút "Khôi phục mặc định" trả system prompt về giá trị gốc', async () => {
    const wrapper = await openPromptTab()

    await wrapper.findAll('textarea')[0].setValue('Prompt đã sửa')
    await wrapper.findAll('button').find((b) => b.text() === 'Khôi phục mặc định')?.trigger('click')
    await flushPromises()

    expect(wrapper.findAll('textarea')[0].element.value).toContain('Sora Agent Studio')
  })

  it('T-07: checkbox thông báo mặc định bật khi chưa cấu hình, tắt đi thì gọi SaveSetting', async () => {
    const { SaveSetting } = await import('../../bindings/sora-agent-studio/core/app')
    const wrapper = await openPromptTab()

    const checkbox = wrapper.find('.sora-cai-dat__toggle-input')
    expect((checkbox.element as HTMLInputElement).checked).toBe(true)

    await checkbox.setValue(false)
    await flushPromises()

    expect(SaveSetting).toHaveBeenCalledWith('notifications_enabled', 'false')
  })
})
