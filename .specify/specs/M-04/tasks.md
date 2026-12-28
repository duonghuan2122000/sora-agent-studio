# Tasks: M-04

- [ ] T001 Tạo `app/ui/src/composables/useInsightPanel.ts`: composable `ref<boolean>` mặc định `false`, trả về `{ visible, toggle, show, hide }`.
- [ ] T002 Sửa `app/ui/src/views/HoiDapView.vue`: import và dùng `useInsightPanel`, thêm nút toggle "Chỉ số nổi bật" trong `.sora-hoi-dap__header` (đổi style khi bật).
- [ ] T003 [P] Sửa `app/ui/src/views/HoiDapView.vue`: thêm `<aside class="sora-hoi-dap__insight">` (render có điều kiện `visible`) gồm tiêu đề + nút đóng, nhãn "AI tự động tạo" + nút "Phân tích lại", card số liệu/biểu đồ cột/nguồn dữ liệu (mock theo `prototype/Main.dc.html`); nút đóng gọi `hide()`.
- [ ] T004 [P] Sửa `app/ui/src/views/HoiDapView.vue`: thêm link "Xem chỉ số nổi bật →" vào bong bóng trả lời `message.id === 2`, gọi `show()` khi bấm.
- [ ] T005 Thêm SCSS cho `.sora-hoi-dap__insight*` trong `<style scoped>` của `HoiDapView.vue` theo BEM, khớp bố cục prototype (width ~300px, card nền trắng bo góc).
- [ ] T006 Sửa `app/ui/src/views/HoiDapView.spec.ts`: test panel ẩn mặc định khi mount; test bấm nút toggle header hiện/ẩn panel; test bấm link trong câu trả lời làm hiện panel.
- [ ] T007 Chạy `npm run check` (lint + typecheck + test) trong `app/ui`, ghi log tóm tắt vào `.specify/specs/M-04/evidence/test-run.log` (chỉ trích dòng tổng kết nếu log dài).
