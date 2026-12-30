# Kế hoạch triển khai: PG-01

## File sẽ sửa

- `app/core/pkg/types/types.go` — thêm field `HasMore bool` vào `ConversationDetail`.
- `app/ui/src/shared/types.ts` — mirror `HasMore` vào interface `ConversationDetail`.
- `app/core/internal/history/history.go` — `Repository.GetConversation` nhận thêm `beforeMessageID int64, limit int`:
  - `limit <= 0` → không giới hạn (lấy toàn bộ, ASC) — dùng cho luồng nội bộ (`SendMessage` build context), giữ nguyên hành vi cũ, không hồi quy (FR-005).
  - `limit > 0` → lấy `limit+1` dòng mới nhất (DESC, có điều kiện `id < beforeMessageID` nếu `beforeMessageID > 0`), xác định `HasMore` nếu dư 1 dòng rồi cắt về đúng `limit`, đảo lại ASC.
- `app/core/app.go`:
  - `App.GetConversation(id int64, beforeMessageID int64, limit int)`: nếu `limit <= 0` thì set `limit = 20` (mặc định 20, đúng FR-001) rồi gọi repository.
  - Call site nội bộ ở luồng `SendMessage` (`a.history.GetConversation(userMsg.ConversationID)`) đổi thành `a.history.GetConversation(userMsg.ConversationID, 0, 0)` — `limit=0` ở tầng repository nghĩa là không giới hạn, giữ nguyên hành vi build ngữ cảnh đầy đủ cho model (FR-005).
- `app/ui/src/composables/useChat.ts` — `loadConversation`: gọi `GetConversation(id, 0, 0)` (giữ hành vi tải trang đầu 20 tin nhắn gần nhất, App.go tự áp mặc định 20); lưu thêm `hasMore` nếu cần dùng sau (PG-02 sẽ dùng, PG-01 chỉ cần gọi đúng chữ ký không vỡ build).
- Cập nhật mock `GetConversation` trong các file test FE gọi hàm này theo chữ ký mới (`useChat.spec.ts` nếu có mock).
- Regenerate Wails bindings (`wails3 generate bindings -f "-tags gtk3" -ts` trong `app/core`, copy sang `app/ui/bindings`) vì đổi chữ ký `App.GetConversation`.

## Quyết định kỹ thuật

- Tách rõ 2 tầng: repository (`limit<=0` = không giới hạn, linh hoạt cho cả nội bộ lẫn IPC) và App (tầng IPC công khai, luôn ép mặc định 20 khi `limit<=0`) — tránh hồi quy luồng build ngữ cảnh LLM (vốn cần toàn bộ lịch sử) mà vẫn đáp ứng đúng tiêu chí "API công khai mặc định trả 20".
- Không đổi cấu trúc bảng `messages`/migration — phân trang dựa thẳng vào `id` (tăng dần theo thời gian tạo), không cần cột mới.

## Rủi ro / lưu ý

- Đổi chữ ký `GetConversation` là breaking change với mọi call site — đã rà đủ 2 nơi Go (`app.go` dòng ~179 và ~335) và 1 nơi FE (`useChat.ts`); không có call site nào khác (đã `grep` toàn repo).
- Bindings TS phải regenerate lại mới khớp chữ ký mới, nếu không `vue-tsc`/test sẽ lỗi do mismatch tham số.
