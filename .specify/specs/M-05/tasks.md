# Tasks: M-05 — ChatErrorCard.vue

- [x] T001 Tạo `app/ui/src/components/sora-chat-error-card/sora-chat-error-card.vue` với props `kind`/`message`/`errorCode`, emit `retry`/`view-detail`, 2 biến thể khớp prototype
- [x] T002 [P] Tạo `app/ui/src/components/sora-chat-error-card/sora-chat-error-card.scss` theo BEM `sora-chat-error-card`, dùng biến `$color-danger`/`$color-danger-soft`
- [x] T003 Viết test `app/ui/src/components/sora-chat-error-card/sora-chat-error-card.spec.ts`: render đúng nội dung/class theo từng `kind`, bấm "Thử lại" phát `retry`, bấm "Xem chi tiết lỗi" phát `view-detail` (chỉ với `unknown`)
- [x] T004 Chạy `vitest run`, `vue-tsc --noEmit`, `eslint .` trong `app/ui`; ghi log tóm tắt vào `.specify/specs/M-05/evidence/test-run.log`
