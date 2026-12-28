# plan.md — D-05

File thêm/sửa:
- `app/core/app.go`: thêm `ExportMarkdownFile(fileID int64, defaultName string) error` —
  mở `runtime.SaveFileDialog` (Wails), ghi nội dung markdown (lấy lại qua
  `a.files.GetOrConvert`) ra đường dẫn người dùng chọn; huỷ dialog → trả về nil, không lỗi.
- `app/ui/wailsjs/go/main/App.d.ts` + `App.js`: thêm tay binding `GetOrConvert`,
  `ExportMarkdownFile` (như cách đã làm tay cho `UploadFile` ở F-06, vì không chạy được
  `wails generate` trong môi trường cloud).
- `app/ui/src/composables/useChat.ts`: thêm nhận diện ý định "xem markdown" bằng regex
  đơn giản trên câu hỏi; nếu khớp và có file `done` gần nhất trong `sessionFiles` → gọi
  `GetOrConvert` thay vì `SendMessage`, push message cục bộ (không gọi `SendMessage`) có
  thêm field `markdownFile` mô tả `{ id, name, content, error }`.
- `app/ui/src/views/HoiDapView.vue`: truyền `sessionFiles` vào `useChat`; render khối
  trả lời markdown riêng (tái dùng `sora-chat-bubble` làm khung ngoài, nội dung bên
  trong là `<pre>` + nút "Tải file .md" gọi `ExportMarkdownFile`).

Quyết định kỹ thuật:
- Nhận diện ý định ở FE bằng regex (`/markdown|dạng md|định dạng md/i`) theo đúng Giả
  định trong spec — không thêm phân loại ý định bằng LLM.
- Tin nhắn markdown là message cục bộ (`id: 0`), không gọi `SendMessage`/không ghi
  `messages` DB — tránh đổi hợp đồng IPC `SendMessage`/bảng `messages` đang dùng cho
  N-05/N-07.
- `ExportMarkdownFile` nhận lại `fileID` (không truyền thẳng content string lớn qua IPC
  2 lần) — gọi lại `GetOrConvert` (đã cache ở D-04) để lấy đúng nội dung, tránh lệch dữ
  liệu nếu người dùng chờ lâu trước khi bấm tải.
- Đặt `ExportMarkdownFile` trong `app.go` cạnh `GetOrConvert` thay vì tạo file core mới,
  vì chỉ là một hàm mỏng gọi `runtime.SaveFileDialog` + `os.WriteFile`.

Rủi ro/BR liên quan:
- Không đổi event/type dùng chung hiện có (`FILE_PARSING_DONE` của F-06) — chỉ đọc
  `sessionFiles` đã có, không sửa `useSessionFiles.ts`.
- `runtime.SaveFileDialog` cần context thật từ Wails — không test được bằng `go test`
  thường (cần GUI/dialog); phần ghi file sau khi có đường dẫn (`os.WriteFile`) tách
  riêng để unit test được mà không cần dialog thật.
