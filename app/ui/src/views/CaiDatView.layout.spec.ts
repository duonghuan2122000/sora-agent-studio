import { describe, it, expect } from 'vitest'
import caiDatViewSource from './CaiDatView.vue?raw'

// G-03: AppShell.vue khoá `.sora-app-shell__content` với overflow:hidden (R-10) — CaiDatView
// phải tự cuộn riêng trong khung đó, nếu không nội dung dài sẽ bị cắt mất, không cuộn được.
describe('G-03: CaiDatView cuộn riêng trong khung AppShell overflow:hidden', () => {
  it('.sora-view--cai-dat có min-height:0 + overflow-y:auto để cuộn riêng', () => {
    const css = caiDatViewSource
    expect(css).toMatch(/\.sora-view--cai-dat\s*\{[^}]*min-height:\s*0/)
    expect(css).toMatch(/\.sora-view--cai-dat\s*\{[^}]*overflow-y:\s*auto/)
  })
})
