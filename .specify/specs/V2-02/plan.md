# Kế hoạch triển khai: V2-02 — LLM trả JSON block thay marker text

**Chế độ**: gọn (BE, 1 làn, 3h)

## File thêm/sửa

- `app/core/pkg/types/types.go`: thêm type `MessageBlock{Type, Content, FileName}` (di chuyển từ `internal/history/content.go`, vì giờ cần mirror ra FE qua `ChatReply.Blocks`) + hằng `BlockTypeText`/`BlockTypeFile`. Thêm `ChatReply.Blocks []MessageBlock` (`omitempty`).
- `app/ui/src/shared/types.ts`: mirror `MessageBlock`/hằng loại block/`ChatReply.blocks`.
- `app/core/internal/history/content.go`: xoá định nghĩa `MessageBlock`/hằng cục bộ, dùng `types.MessageBlock` (import `pkg/types`) — không định nghĩa lặp (quy ước dự án).
- `app/core/app.go`: đổi `fileMarkerInstruction` sang yêu cầu trả lời bằng mảng JSON block (schema `[{"type":"text"|"file","content":"...","filename":"..."}]`) khi cố ý tạo file, thay vì chèn chỉ báo cuối text; **xoá** `fileMarkerRe`/`extractGeneratedFile` (thay bằng `history.ParseMessageContent`, đã làm đúng việc này từ `V2-01`, đọc được cả định dạng mới lẫn marker cũ). `SendMessage`: `blocks := history.ParseMessageContent(result.Content)` → `content` hiển thị/lưu DB = `history.SerializeMessageContent(blocks)`; `clean` (cho `ChatReply.Message.Content`) = nối các block `text` bằng `"\n\n"`; `GeneratedFile` = block `file` đầu tiên (nếu có); gắn `Blocks: blocks` vào `ChatReply`. Token ước lượng dùng `clean` (giữ như cũ).
- `App.GetConversation`: đổi từ gọi `extractGeneratedFile` sang `history.ParseMessageContent(m.Content)` cho message `assistant` — cùng 1 cơ chế đọc cho cả lần hỏi đầu lẫn mở lại hội thoại cũ (nhất quán, đúng FR-002).
- `app/core/app_test.go`: cập nhật các test V-06 cũ theo format lưu mới (DB giờ lưu JSON block, không còn chuỗi `sora-file` thô); thêm test: AI trả JSON block hợp lệ → `Blocks`/`GeneratedFile`/`Content` đúng; AI trả JSON sai định dạng khi lẽ ra phải tạo file → fallback 1 block text, không lỗi.

## Quyết định kỹ thuật

- Tái dùng `history.ParseMessageContent`/`SerializeMessageContent` (đã có từ `V2-01`) làm nguồn đọc/ghi duy nhất — không viết thêm parser riêng ở `app.go`, tránh 2 nơi cùng đoán định dạng content (đúng tinh thần root-cause, DRY).
- `MessageBlock` chuyển từ `internal/history` sang `pkg/types` vì giờ nó đi qua IPC (`ChatReply.Blocks`) — theo quy ước dự án "type dùng chung định nghĩa 1 chỗ, không lặp".
- Giữ `ChatReply.Message.Content`/`GeneratedFile` hoạt động y hệt trước (FE chưa đổi, theo spec ngoài phạm vi `V2-03`) — chỉ đổi nguồn lấy dữ liệu (từ regex marker → từ block đã parse).
- Prompt hướng dẫn: chỉ trả JSON (không kèm text ngoài mảng) khi cố ý tạo file; câu hỏi thường vẫn trả lời tự nhiên bằng text, không ép JSON cho mọi câu trả lời (giữ đúng tinh thần "chỉ khi" của `V-06`/FR-001).

## Rủi ro

- Test V-06 cũ mock LLM trả `<!--sora-file:...-->` (marker cũ) vẫn phải PASS không đổi hành vi quan sát được (`GeneratedFile`/`Content` output) — chỉ đổi cách lưu DB (JSON block thay vì raw text có marker), cần cập nhật đúng phần assertion đó, không đổi phần còn lại.
- Đảm bảo không còn chỗ nào khác trong `app.go` gọi `extractGeneratedFile`/`fileMarkerRe` sau khi xoá (grep xác nhận trước khi xoá).
