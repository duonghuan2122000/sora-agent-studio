import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createRouter, createWebHashHistory } from 'vue-router'
import AppShell from './AppShell.vue'
import HoiDapView from '../views/HoiDapView.vue'
import CaiDatView from '../views/CaiDatView.vue'

// HoiDapView dùng useSessionFiles (F-06), đăng ký EventsOn ngay trong setup (đồng bộ) — mock để
// không chạm window.runtime/window.go thật khi chạy test ngoài ứng dụng Wails.
vi.mock('../../wailsjs/runtime/runtime', () => ({ EventsOn: vi.fn(() => () => {}) }))
vi.mock('../../wailsjs/go/main/App', () => ({
  UploadFile: vi.fn(async () => ({})),
  ListConversations: vi.fn(async () => []),
}))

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
})
