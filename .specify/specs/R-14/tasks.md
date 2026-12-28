# Tasks — R-14

- [x] T001 Đọc `app/ui/src/views/HoiDapView.vue` quanh `openFilePicker()`/`onFileInputChange()`/`<input type="file">` — không thấy xử lý sự kiện bất thường.
- [x] T002 Đọc `app/core/main.go` và `app/core/app.go` tìm `OnBeforeClose`/window-close handler — không có handler nào.
- [x] T003 Thử tái hiện: `cd app/core && xvfb-run -a wails build` — thất bại ở bước compile vì thiếu `webkit2gtk-4.0` (pkg-config), log lưu ở `.specify/specs/R-14/evidence/build.log`.
- [x] T004 [P] Ghi kết luận điều tra vào `spec.md`/`plan.md`/`wiki-note.md`: không tái hiện được trong cloud, không có bằng chứng code để áp fix, đề xuất xác nhận trên máy thật.
- [x] T005 (Lần 1) Không áp dụng code fix (không có cơ sở, chưa build được).
- [x] T006 Build lại bằng `xvfb-run wails build -tags webkit2_41` (gói `libwebkit2gtk-4.1-dev` có sẵn) — thành công.
- [x] T007 Chạy thử thật qua `Xvfb`+`fluxbox`+`xdotool`: bấm icon đính kèm → dialog GTK → Cancel/Escape → không tái hiện được bug gốc với code input HTML.
- [x] T008 Thêm `app/core/app.go`: `App.SelectFiles()` dùng `runtime.OpenMultipleFilesDialog`.
- [x] T009 Thêm `app/ui/src/composables/useSessionFiles.ts`: `uploadFilePaths(paths: string[])`.
- [x] T010 Sửa `app/ui/src/views/HoiDapView.vue`: `openFilePicker()` gọi `SelectFiles()` IPC, xoá `<input type="file">` ẩn + CSS liên quan.
- [x] T011 Build lại, generate bindings (`wailsjs/go/main/App.d.ts`/`.js`), chạy thử thật xác nhận: Cancel/Escape dialog native → app không đóng, mở lại được.
- [x] T012 Cập nhật test: `HoiDapView.spec.ts` (mock `SelectFiles`, case chọn file + case hủy dialog), `useSessionFiles.spec.ts` (`uploadFilePaths`).
- [x] T013 Chạy `go build`, `go test`, `golangci-lint run`, `vue-tsc --noEmit`, `eslint`, `vitest run` — không có lỗi mới (1 fail `vitest` có sẵn từ trước, xác nhận qua `git stash`).
