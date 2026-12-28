# Wiki note: F-06

Đã làm: nối sidebar "File trong phiên này" ở màn Hỏi đáp với IPC `UploadFile` thật (F-05) thay vì mock; trạng thái mỗi file ("đang xử lý"/đã xong/lỗi) đi hoàn toàn theo event `file:parsing-started`/`file:parsing-done`, khớp theo `file.id`. Áp dụng cho cả kéo-thả vào khung chat (overlay M-06) lẫn chọn file qua nút "Đính kèm file" (input file ẩn).

File code chính:
- `app/ui/src/composables/useSessionFiles.ts` (mới) — state + `uploadFiles()`.
- `app/ui/src/components/sora-file-chip/sora-file-chip.vue`/`.scss` — thêm prop `status`.
- `app/ui/src/views/HoiDapView.vue` — bỏ mock, dùng composable trên.
- `app/ui/wailsjs/go/main/App.d.ts`/`App.js` — bổ sung tay binding `UploadFile` (CLI `wails generate` không chạy được trong môi trường cloud; có để lại ghi chú trong code).

Quyết định/quy tắc mới:
- Trạng thái file UI luôn suy từ event IPC (`FILE_PARSING_STARTED`/`FILE_PARSING_DONE`), không suy từ promise `UploadFile()` resolve — để đúng khi nạp nhiều file song song, khớp bằng `file.id`.
- Lấy path file thật qua `(file as any).path` (Wails patch cho cả drag-drop lẫn `<input type="file">`), fallback `file.name` khi thiếu (test/browser thường).
- Khi test mount component gọi `useSessionFiles`/IPC thật (ví dụ qua `AppShell.spec.ts` dựng cả `HoiDapView`), phải mock `wailsjs/runtime/runtime` và `wailsjs/go/main/App` vì `EventsOn` được gọi đồng bộ ngay trong setup, không chỉ trong `onMounted` async như các view khác.

Trang wiki nên cập nhật: `wiki/pages/nghiep-vu-cot-loi.md` (luồng nạp file ở màn Hỏi đáp hết mock), `wiki/pages/kien-truc-ky-thuat.md` (ghi chú binding `wailsjs/go/main/App` cần sửa tay khi không có CLI `wails`, và quy ước mock IPC/event trong test).
