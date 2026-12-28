# Tasks: F-06

- [x] T001 Thêm binding `UploadFile` vào `app/ui/wailsjs/go/main/App.d.ts` và `app/ui/wailsjs/go/main/App.js` (tay, theo đúng pattern các hàm hiện có, vì `wails` CLI không chạy được trong môi trường cloud)
- [x] T002 Tạo `app/ui/src/composables/useSessionFiles.ts`: state `files` (id, name, ext, status), hàm `uploadFiles(files: File[])` gọi `UploadFile` IPC + lắng nghe `FILE_PARSING_STARTED`/`FILE_PARSING_DONE` (khớp theo `file.id`), dọn listener khi unmount
- [x] T003 [P] Thêm prop `status?: 'processing' | 'done' | 'error'` vào `app/ui/src/components/sora-file-chip/sora-file-chip.vue` + style tương ứng trong `sora-file-chip.scss` (mặc định `'done'`, không phá API cũ)
- [x] T004 Sửa `app/ui/src/views/HoiDapView.vue`: bỏ mảng `sessionFiles` mock, dùng `useSessionFiles()`, nối `useFileDragOverlay` callback và nút "Đính kèm file" (thêm `<input type="file" multiple>` ẩn) vào `uploadFiles`
- [x] T005 [P] Test `app/ui/src/composables/useSessionFiles.spec.ts`: mock `UploadFile`/`EventsOn`/`EventsOff`, kiểm tra file lên list ngay khi có `FILE_PARSING_STARTED`, cập nhật đúng trạng thái khi có `FILE_PARSING_DONE` (thành công và lỗi), nhiều file độc lập không lẫn trạng thái
- [x] T006 [P] Cập nhật `app/ui/src/components/sora-file-chip/sora-file-chip.spec.ts`: thêm case hiển thị trạng thái "đang xử lý"/lỗi theo prop `status`
- [x] T007 Cập nhật `app/ui/src/views/HoiDapView.spec.ts`: test gọi `uploadFiles` khi thả file vào vùng chat và khi chọn qua input file, sidebar không còn chứa dữ liệu mock cứng
- [x] T008 Chạy `vitest run`, `eslint .`, `vue-tsc --noEmit` trong `app/ui`; ghi log tóm tắt (đuôi `tail -40`) vào `.specify/specs/F-06/evidence/test-output.txt` làm bằng chứng
