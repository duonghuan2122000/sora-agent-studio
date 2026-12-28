# Kế hoạch triển khai: F-06

## File sẽ thêm/sửa

- `app/ui/src/composables/useSessionFiles.ts` (mới) — state danh sách file phiên này, lắng nghe `FILE_PARSING_STARTED`/`FILE_PARSING_DONE`, hàm `uploadFiles(files: File[])` gọi `UploadFile` IPC.
- `app/ui/src/composables/useSessionFiles.spec.ts` (mới) — test composable với `UploadFile`/`EventsOn` mock.
- `app/ui/src/components/sora-file-chip/sora-file-chip.vue` + `.scss` — thêm prop `status?: 'processing' | 'done' | 'error'` (mặc định `'done'` để không phá API cũ), hiển thị nhãn trạng thái thay cho `sizeLabel` khi đang xử lý/lỗi.
- `app/ui/src/components/sora-file-chip/sora-file-chip.spec.ts` — thêm case cho prop `status`.
- `app/ui/src/views/HoiDapView.vue` — bỏ mảng `sessionFiles` mock; dùng `useSessionFiles()`; nối `useFileDragOverlay` callback và nút "Đính kèm file" (input file ẩn) vào `uploadFiles`.
- `app/ui/src/views/HoiDapView.spec.ts` — cập nhật/thêm test cho luồng thật (mock IPC + event, kiểm tra file lên sidebar với đúng trạng thái).
- `app/ui/wailsjs/go/main/App.d.ts`, `app/ui/wailsjs/go/main/App.js` — bổ sung binding `UploadFile` (chưa có, CLI `wails` không chạy được trong môi trường cloud nên thêm tay theo đúng pattern các hàm hiện có).

## Quyết định kỹ thuật chính

- Trạng thái file trong sidebar đi hoàn toàn theo event `FILE_PARSING_STARTED`/`FILE_PARSING_DONE` (không suy ra từ việc `await UploadFile()` resolve) để đúng FR-003 ("dựa trên sự kiện tiến trình thật") và để hoạt động đúng khi nạp nhiều file song song.
- Khớp file trong sidebar với event bằng `file.id` (khoá chính bảng `files`, có ngay trong payload `FILE_PARSING_STARTED`) — không khớp theo tên/path để tránh đụng khi thả trùng tên file nhiều lần.
- Lấy đường dẫn file thật từ `File.path` (Wails patch thuộc tính này trên đối tượng `File` cho cả kéo-thả lẫn `<input type="file">`); fallback `file.name` nếu thiếu để không crash khi chạy test/dev trên trình duyệt thường.
- Nút "Đính kèm file" ở thanh nhập liệu dùng `<input type="file" multiple>` ẩn (cùng pattern với `sora-dropzone`) thay vì nhúng cả component `sora-dropzone` (vốn là empty-state lớn, không hợp bố cục thanh nhập liệu) — vẫn tái dùng đúng hành vi lấy file thật mà C-04 đã định nghĩa.
- `UploadFile` lỗi (reject) chỉ cần `catch` nuốt lỗi phía gọi, vì trạng thái lỗi đã được phản ánh qua event `FILE_PARSING_DONE` kèm `error`.

## Rủi ro / BR liên quan

- `App.d.ts`/`App.js` là file wails tự sinh — sửa tay có rủi ro lệch khi ai đó chạy lại `wails generate` sau này; ghi chú rõ trong code để lần sau không bị ghi đè mất.
- Agent khác (M-08) cũng sửa `HoiDapView.vue` song song ở worktree khác — xung đột merge dự kiến, không cần tự né theo chỉ dẫn đầu vào.
- Theo `wiki/pages/moi-truong-thi-cong.md`: không có GUI thật để test kéo-thả tay; test bằng cách giả lập `DragEvent`/gọi trực tiếp hàm composable, giống cách M-06 đã làm.
