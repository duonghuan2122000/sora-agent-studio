import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createWebHashHistory } from 'vue-router'
import appShellSource from '../components/AppShell.vue?raw'
import hoiDapViewSource from './HoiDapView.vue?raw'
import AppShell from '../components/AppShell.vue'
import HoiDapView from './HoiDapView.vue'
import CaiDatView from './CaiDatView.vue'

// R-10: sidebar lịch sử và khung chat phải tự cuộn riêng trong vùng cố định của AppShell,
// không được đẩy cuộn dọc toàn trang (nav AppShell phải luôn hiện cố định).
const manyConversations = Array.from({ length: 12 }, (_, i) => ({
  id: i + 1,
  title: `Hội thoại ${i + 1}`,
  createdAt: '',
  updatedAt: '',
}))

vi.mock('@wailsio/runtime', () => ({ Events: { On: vi.fn(() => () => {}) } }))
vi.mock('../../bindings/sora-agent-studio/core/app', () => ({
  UploadFile: vi.fn(async () => ({})),
  ListConversations: vi.fn(async () => manyConversations),
  ListConnections: vi.fn(async () => []),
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

describe('R-10: khoá chiều cao AppShell, cuộn riêng sidebar/chat', () => {
  it('render 12 hội thoại không lỗi, nav AppShell vẫn có mặt cùng lúc với toàn bộ lịch sử', async () => {
    const router = createTestRouter()
    router.push('/hoi-dap')
    await router.isReady()

    const wrapper = mount(AppShell, { global: { plugins: [router] } })
    await flushPromises()

    expect(wrapper.findAll('.sora-app-shell__nav-item')).toHaveLength(2)
    // R-15: lịch sử hội thoại đã chuyển lên AppShell.
    expect(wrapper.findAll('.sora-app-shell__history-item')).toHaveLength(12)
  })

  it('AppShell khoá height:100vh + overflow:hidden (không cho toàn trang cuộn), sidebar lịch sử có min-height:0 để cuộn riêng', () => {
    const css = appShellSource
    expect(css).toMatch(/\.sora-app-shell\s*\{[^}]*height:\s*100vh/)
    expect(css).toMatch(/\.sora-app-shell\s*\{[^}]*overflow:\s*hidden/)
    expect(css).not.toMatch(/\.sora-app-shell\s*\{[^}]*min-height:\s*100vh/)
    expect(css).toMatch(/&__sidebar\s*\{[^}]*min-height:\s*0/)
    expect(css).toMatch(/&__history\s*\{[^}]*overflow:\s*auto/)
  })

  it('HoiDapView khoá height:100% + overflow:hidden ở gốc, main có min-height:0 để cuộn riêng', () => {
    const css = hoiDapViewSource
    expect(css).toMatch(/\.sora-view--hoi-dap\s*\{[^}]*height:\s*100%/)
    expect(css).toMatch(/\.sora-view--hoi-dap\s*\{[^}]*overflow:\s*hidden/)
    // G-01: không còn cột "File trong phiên này" riêng trong HoiDapView.
    expect(css).not.toMatch(/\.sora-hoi-dap__sidebar\s*\{/)
    expect(css).toMatch(/\.sora-hoi-dap__main\s*\{[^}]*min-height:\s*0/)
    // vùng cuộn riêng của khung chat đã có sẵn từ trước, vẫn phải giữ nguyên
    expect(css).toMatch(/\.sora-hoi-dap__chat\s*\{[^}]*overflow:\s*auto/)
  })
})
