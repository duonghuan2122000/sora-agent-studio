import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount as rawMount, flushPromises, type VueWrapper } from '@vue/test-utils'
import { createRouter, createWebHashHistory } from 'vue-router'
import AppShell from './AppShell.vue'
import HoiDapView from '../views/HoiDapView.vue'
import CaiDatView from '../views/CaiDatView.vue'
import { resetConversationHistory } from '../composables/useConversationHistory'
import { resetAppUpdate } from '../composables/useAppUpdate'
import { FILE_PARSING_STARTED, FOCUS_CONVERSATION } from '../shared/events'

// HoiDapView/AppShell dùng useSessionFiles (F-06/G-01), đăng ký EventsOn ngay trong setup (đồng
// bộ) — mock giữ lại listener để test có thể giả lập event thật, không chạm window.runtime thật.
const { listeners } = vi.hoisted(() => ({ listeners: {} as Record<string, ((...args: unknown[]) => void)[]> }))
vi.mock('@wailsio/runtime', () => ({
  Events: {
    On: vi.fn((event: string, cb: (...args: unknown[]) => void) => {
      listeners[event] = listeners[event] ?? []
      listeners[event].push(cb)
      return () => {
        listeners[event] = (listeners[event] ?? []).filter((f) => f !== cb)
      }
    }),
  },
}))
function emit(event: string, data: unknown) {
  for (const cb of listeners[event] ?? []) cb({ data })
}
const listConversationsMock = vi.fn(async () => [
  { id: 1, title: 'Tóm tắt báo cáo Q4', createdAt: '', updatedAt: '' },
  { id: 2, title: 'So sánh 2 bảng Excel chi phí', createdAt: '', updatedAt: '' },
])
const getConversationMock = vi.fn(async (id: number) => ({
  conversation: { id, title: '', createdAt: '', updatedAt: '' },
  messages: [],
}))
// U-07: AppShell gọi checkForUpdate() khi mount — mặc định "không có bản mới" cho test cũ.
const checkForUpdateMock = vi.fn(async () => ({ available: false, version: '', downloadUrl: '' }))
vi.mock('../../bindings/sora-agent-studio/core/app', () => ({
  UploadFile: vi.fn(async () => ({})),
  ListConversations: () => listConversationsMock(),
  GetConversation: (id: number) => getConversationMock(id),
  CheckForUpdate: () => checkForUpdateMock(),
  // CaiDatView mount qua route /cai-dat dùng usePromptSettings/useNotificationSettings (S-07/T-07).
  GetSetting: vi.fn(async () => ''),
  SaveSetting: vi.fn(async () => {}),
}))

// R-15: useConversationHistory là state singleton — tránh watcher của instance mount() trước rò
// rỉ sang test sau bằng cách luôn unmount.
const mountedWrappers: VueWrapper[] = []
function mount(...args: Parameters<typeof rawMount>): ReturnType<typeof rawMount> {
  const wrapper = rawMount(...args)
  mountedWrappers.push(wrapper)
  return wrapper
}

beforeEach(() => {
  resetConversationHistory()
  resetAppUpdate()
  listConversationsMock.mockClear()
  getConversationMock.mockClear()
  checkForUpdateMock.mockClear()
  for (const k of Object.keys(listeners)) delete listeners[k]
})

afterEach(() => {
  for (const w of mountedWrappers.splice(0)) w.unmount()
})

function createTestRouter() {
  return createRouter({
    history: createWebHashHistory(),
    routes: [
      { path: '/', redirect: '/hoi-dap' },
      { path: '/hoi-dap', name: 'hoi-dap', component: HoiDapView },
      { path: '/cai-dat', name: 'cai-dat', component: CaiDatView },
    ],
  })
}

describe('AppShell', () => {
  it('renders sidebar with 2 nav items and switches route on navigation', async () => {
    const router = createTestRouter()
    router.push('/hoi-dap')
    await router.isReady()

    const wrapper = mount(AppShell, { global: { plugins: [router] } })

    const navItems = wrapper.findAll('.sora-app-shell__nav-item')
    expect(navItems).toHaveLength(2)
    expect(wrapper.text()).toContain('Sora Agent')
    expect(wrapper.find('.sora-view--hoi-dap').exists()).toBe(true)

    await router.push('/cai-dat')
    await wrapper.vm.$nextTick()

    expect(wrapper.find('.sora-view--cai-dat').exists()).toBe(true)
    expect(wrapper.find('.sora-view--hoi-dap').exists()).toBe(false)
  })

  it('G-02: ẩn khối "Lịch sử hội thoại" khi ở màn Cài đặt, hiện lại khi quay về Hỏi đáp', async () => {
    const router = createTestRouter()
    router.push('/cai-dat')
    await router.isReady()

    const wrapper = mount(AppShell, { global: { plugins: [router] } })
    await flushPromises()

    expect(wrapper.find('.sora-view--hoi-dap').exists()).toBe(false)
    // Dữ liệu vẫn tải ngầm (không ẩn bằng cách bỏ tải), chỉ ẩn phần render.
    expect(listConversationsMock).toHaveBeenCalled()
    expect(wrapper.find('.sora-app-shell__history').exists()).toBe(false)
    expect(wrapper.findAll('.sora-app-shell__history-item')).toHaveLength(0)

    await router.push('/hoi-dap')
    await flushPromises()

    expect(wrapper.find('.sora-app-shell__history').exists()).toBe(true)
    expect(wrapper.findAll('.sora-app-shell__history-item')).toHaveLength(2)
  })

  it('G-02/R-15: bấm 1 mục lịch sử ở màn Hỏi đáp → mở đúng hội thoại đó', async () => {
    const router = createTestRouter()
    router.push('/hoi-dap')
    await router.isReady()

    const wrapper = mount(AppShell, { global: { plugins: [router] } })
    await flushPromises()

    await wrapper.findAll('.sora-app-shell__history-item')[1].trigger('click')
    await flushPromises()

    expect(router.currentRoute.value.path).toBe('/hoi-dap')
    expect(getConversationMock).toHaveBeenCalledWith(2)
  })

  it('R-15: bấm "Phiên hỏi đáp mới" từ màn Cài đặt → chuyển sang Hỏi đáp', async () => {
    const router = createTestRouter()
    router.push('/cai-dat')
    await router.isReady()

    const wrapper = mount(AppShell, { global: { plugins: [router] } })
    await flushPromises()

    await wrapper.find('.sora-app-shell__new-session').trigger('click')
    await flushPromises()

    expect(router.currentRoute.value.path).toBe('/hoi-dap')
  })

  it('T-06: nhận FOCUS_CONVERSATION từ màn Cài đặt → chuyển sang Hỏi đáp + mở đúng hội thoại', async () => {
    const router = createTestRouter()
    router.push('/cai-dat')
    await router.isReady()

    mount(AppShell, { global: { plugins: [router] } })
    await flushPromises()

    emit(FOCUS_CONVERSATION, { conversationId: 2 })
    await flushPromises()

    expect(router.currentRoute.value.path).toBe('/hoi-dap')
    expect(getConversationMock).toHaveBeenCalledWith(2)
  })

  it('G-01: "File trong phiên này" hiện trong sidebar chung khi ở Hỏi đáp, ẩn ở Cài đặt', async () => {
    const router = createTestRouter()
    router.push('/hoi-dap')
    await router.isReady()

    const wrapper = mount(AppShell, { global: { plugins: [router] } })
    await flushPromises()

    expect(wrapper.find('.sora-app-shell__files').exists()).toBe(false)

    emit(FILE_PARSING_STARTED, { id: 1, path: 'a.pdf', name: 'a.pdf', fileType: 'pdf', createdAt: '' })
    await wrapper.vm.$nextTick()

    expect(wrapper.find('.sora-app-shell__files').exists()).toBe(true)
    expect(wrapper.find('.sora-app-shell__files').text()).toContain('a.pdf')

    await router.push('/cai-dat')
    await wrapper.vm.$nextTick()

    expect(wrapper.find('.sora-app-shell__files').exists()).toBe(false)
  })
})
