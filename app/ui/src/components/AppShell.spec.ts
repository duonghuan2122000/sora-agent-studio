import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount as rawMount, flushPromises, type VueWrapper } from '@vue/test-utils'
import { createRouter, createWebHashHistory } from 'vue-router'
import AppShell from './AppShell.vue'
import HoiDapView from '../views/HoiDapView.vue'
import CaiDatView from '../views/CaiDatView.vue'
import { resetConversationHistory } from '../composables/useConversationHistory'
import { resetAppUpdate } from '../composables/useAppUpdate'

// HoiDapView dùng useSessionFiles (F-06), đăng ký EventsOn ngay trong setup (đồng bộ) — mock để
// không chạm window.runtime/window.go thật khi chạy test ngoài ứng dụng Wails.
vi.mock('@wailsio/runtime', () => ({ Events: { On: vi.fn(() => () => {}) } }))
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

  it('R-15: hiện danh sách lịch sử hội thoại ở menu chính kể cả khi đang ở màn Cài đặt', async () => {
    const router = createTestRouter()
    router.push('/cai-dat')
    await router.isReady()

    const wrapper = mount(AppShell, { global: { plugins: [router] } })
    await flushPromises()

    expect(wrapper.find('.sora-view--hoi-dap').exists()).toBe(false)
    expect(listConversationsMock).toHaveBeenCalled()
    expect(wrapper.findAll('.sora-app-shell__history-item')).toHaveLength(2)
  })

  it('R-15: bấm 1 mục lịch sử từ màn Cài đặt → chuyển sang Hỏi đáp và mở đúng hội thoại đó', async () => {
    const router = createTestRouter()
    router.push('/cai-dat')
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
})
