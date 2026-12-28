# Tasks: M-06 — Overlay kéo-thả file phủ khung chat

- [x] T001 Viết composable `useFileDragOverlay` (state `isDragging`, đếm dragDepth, handlers dragenter/dragover/dragleave/drop, callback khi drop) tại `app/ui/src/composables/useFileDragOverlay.ts`
- [x] T002 [P] Viết test cho composable (giả lập DragEvent: dragenter nhiều lần không nhấp nháy, dragleave hết độ sâu thì ẩn, drop phát đúng danh sách file) tại `app/ui/src/composables/useFileDragOverlay.spec.ts`
- [x] T003 [P] Viết component `sora-drag-overlay` (hiển thị overlay theo phong cách `sora-dropzone--active`, class BEM `sora-drag-overlay`) tại `app/ui/src/components/sora-drag-overlay/sora-drag-overlay.vue` và `app/ui/src/components/sora-drag-overlay/sora-drag-overlay.scss`
- [x] T004 [P] Viết test cho `sora-drag-overlay` (render khi prop active=true/false) tại `app/ui/src/components/sora-drag-overlay/sora-drag-overlay.spec.ts`
- [x] T005 Gắn composable vào `HoiDapView.vue`: bọc `.sora-hoi-dap__body` với các listener dragenter/dragover/dragleave/drop, render `sora-drag-overlay` khi `isDragging`, lưu danh sách file thả gần nhất (chưa xử lý nghiệp vụ) tại `app/ui/src/views/HoiDapView.vue`
- [x] T006 Cập nhật/viết test cho `HoiDapView.vue` (giả lập DragEvent thật trên vùng chat: dragenter→overlay hiện, drop→overlay ẩn + nhận đúng danh sách file) tại `app/ui/src/views/HoiDapView.spec.ts`
- [x] T007 Chạy `eslint .`, `vue-tsc --noEmit`, `vitest run` trong `app/ui`, ghi log kết quả ra `.specify/specs/M-06/evidence/test-run.log` làm bằng chứng
