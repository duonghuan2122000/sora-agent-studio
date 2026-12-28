# C-06 — sora-chat-bubble (role user/assistant)

- Component: `app/ui/src/components/sora-chat-bubble/sora-chat-bubble.vue`
- Props: `role: 'user' | 'assistant'` (bắt buộc, không có default).
- Slot mặc định: nội dung tin nhắn, render trong `.sora-chat-bubble__content`.
- Class BEM: `sora-chat-bubble`, `sora-chat-bubble--user` (căn phải, nền `$color-accent`), `sora-chat-bubble--assistant` (căn trái, nền `$color-surface` + border).
- Test: `sora-chat-bubble.spec.ts` — render đúng class theo từng role, đúng nội dung slot. Pass vitest/eslint/vue-tsc.
- Phụ thuộc N-05, N-06 đã có sẵn trên `master` (xác nhận qua `app/ui/src/components/` và commit `b430ba8`).
- Không có quyết định tự chọn ngoài phạm vi — làm đúng mô tả trong `docs/lo-trinh.md`.
