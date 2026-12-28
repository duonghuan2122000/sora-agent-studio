# Tasks — R-14

- [x] T001 Đọc `app/ui/src/views/HoiDapView.vue` quanh `openFilePicker()`/`onFileInputChange()`/`<input type="file">` — không thấy xử lý sự kiện bất thường.
- [x] T002 Đọc `app/core/main.go` và `app/core/app.go` tìm `OnBeforeClose`/window-close handler — không có handler nào.
- [x] T003 Thử tái hiện: `cd app/core && xvfb-run -a wails build` — thất bại ở bước compile vì thiếu `webkit2gtk-4.0` (pkg-config), log lưu ở `.specify/specs/R-14/evidence/build.log`.
- [x] T004 [P] Ghi kết luận điều tra vào `spec.md`/`plan.md`/`wiki-note.md`: không tái hiện được trong cloud, không có bằng chứng code để áp fix, đề xuất xác nhận trên máy thật.
- [x] T005 Không áp dụng code fix (không có cơ sở) — không có task implement code cho hạng mục này.
