# Wiki note: M-06 — Overlay kéo-thả file phủ khung chat

- Đã làm: lắng nghe dragenter/dragover/dragleave/drop thật trên khung chat (`HoiDapView.sora-hoi-dap__body`), hiện overlay `sora-drag-overlay` khi kéo file vào, ẩn overlay + phát danh sách `File[]` khi thả. Chưa xử lý nghiệp vụ file (nối thật ở F-06).
- File code chính:
  - `app/ui/src/composables/useFileDragOverlay.ts` — composable thuần, đếm `dragDepth` để tránh overlay nhấp nháy khi kéo qua phần tử con.
  - `app/ui/src/components/sora-drag-overlay/sora-drag-overlay.vue` + `.scss` — component overlay, tái dùng phong cách `sora-dropzone--active`.
  - `app/ui/src/views/HoiDapView.vue` — gắn listener vào `.sora-hoi-dap__body`, render overlay, lưu `lastDroppedFiles`.
- Quyết định/quy tắc mới: kỹ thuật đếm độ sâu dragenter/dragleave (`dragDepth`) để tránh nhấp nháy overlay — nên ghi vào trang kiến trúc kỹ thuật nếu các hạng mục kéo-thả khác (F-06...) cần áp dụng lại pattern này.
- Trang wiki nên cập nhật: `wiki/pages/kien-truc-ky-thuat.md` (thêm ghi chú pattern drag depth cho UI kéo-thả), `wiki/pages/lo-trinh-va-lan.md` (M-06 chuyển sang ✅, do batch runner cập nhật).
- Test/bằng chứng: `.specify/specs/M-06/evidence/test-run.log` (eslint + vue-tsc + vitest đều pass, 75 test).
