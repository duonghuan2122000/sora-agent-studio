# wiki-note — D-05

Đã làm: FE nhận diện ý định "xem file dạng markdown" bằng regex đơn giản
(`markdown|dạng md|định dạng md`), lấy nội dung thật qua `GetOrConvert` (D-04) thay vì
gọi LLM, hiển thị khối trả lời "Đây là nội dung đã chuyển đổi sang Markdown" trong chat
+ nút "Tải file .md" ghi ra đĩa qua `runtime.SaveFileDialog` (Wails).

File code chính:
- `app/core/app.go` — thêm `ExportMarkdownFile(fileID, defaultName)` + helper
  `writeMarkdownToPath` (tách riêng để test không cần dialog thật).
- `app/core/app_export_test.go` — test ghi file.
- `app/ui/wailsjs/go/main/App.d.ts`/`App.js` — thêm tay binding `GetOrConvert`,
  `ExportMarkdownFile` (chưa chạy lại `wails generate` được trong cloud).
- `app/ui/src/composables/useChat.ts` — `useChat(sessionFiles)` nhận thêm tham số
  `sessionFiles`, thêm `ChatMessage.markdownFile`.
- `app/ui/src/views/HoiDapView.vue` — render khối markdown + nút tải.

Quyết định/quy tắc mới:
- Khối trả lời markdown là message **cục bộ** (`id: 0`), không gọi `SendMessage`,
  không lưu vào bảng `messages` — tránh đụng hợp đồng `SendMessage`/lịch sử hội thoại.
- "File gần nhất" = file cuối cùng có `status === 'done'` trong `sessionFiles` (F-06).
- Nhận diện ý định bằng regex ở FE, không dùng LLM phân loại (đủ cho tiêu chí xong).

Trang wiki nên cập nhật: `wiki/pages/nghiep-vu-cot-loi.md` (luồng "xem markdown" trong
nhóm Hỏi đáp/chuyển đổi), `wiki/pages/kien-truc-ky-thuat.md` (thêm `GetOrConvert`,
`ExportMarkdownFile` vào danh sách IPC đã có, quy ước binding tay wailsjs), và
`wiki/pages/lo-trinh-va-lan.md` (D-05 done).
