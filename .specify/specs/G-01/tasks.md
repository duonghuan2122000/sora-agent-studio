# Tasks: G-01 — Gộp cột "File trong phiên này" vào sidebar chung

- [X] T001 Thêm khối "File trong phiên này" vào sidebar chung trong `app/ui/src/components/AppShell.vue`: import `useSessionFiles`, gọi lấy `files`, render dưới "Lịch sử hội thoại" (`sora-file-chip` cho từng file), chỉ hiện khi `router.currentRoute.value.path === '/hoi-dap'`; thêm SCSS tương ứng (`&__files`, tái dùng pattern `&__section-label`)
- [X] T002 Xoá `<aside class="sora-hoi-dap__sidebar">` và SCSS `.sora-hoi-dap__sidebar`/`.sora-hoi-dap__files`/`.sora-hoi-dap__section-label` (nếu không còn dùng chỗ khác) trong `app/ui/src/views/HoiDapView.vue`; giữ nguyên mọi chỗ dùng `sessionFiles` cho logic chat
- [X] T003 [P] Cập nhật test layout: `app/ui/src/views/HoiDapView.layout.spec.ts` (bỏ assertion về cột file riêng nếu có) và `app/ui/src/components/AppShell.spec.ts` (thêm test: khối file hiện đúng khi có session file và ở route `/hoi-dap`)
- [X] T004 Chạy `vitest run` trong `app/ui`, chụp/ghi lại kết quả tổng kết vào `.specify/specs/G-01/evidence/vitest-run.txt`
