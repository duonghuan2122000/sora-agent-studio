# C-08 — sora-modal

- Component: `app/ui/src/components/sora-modal/sora-modal.vue` (+ `.scss`, `.spec.ts`).
- Props: `open: boolean`. Emit: `close`.
- Slots: `header`, `body`, `footer`.
- Đóng qua click backdrop hoặc nút close (icon X) ở header — cả hai emit `close`, không tự đổi `open` (do component cha điều khiển qua prop, giống pattern `v-model` một chiều của các component khác trong làn C).
- Khớp preview `prototype/Components.dc.html` phần "sora-modal" (ví dụ "Xoá hội thoại này?").
- Test Vitest: ẩn khi `open=false`, hiện + render slot khi `open=true`, emit `close` khi click backdrop/nút đóng.
- Đã pass: `vitest run`, `eslint`, `vue-tsc --noEmit` (batch mode — không cập nhật `docs/lo-trinh.md`/`wiki/` ở đây).
