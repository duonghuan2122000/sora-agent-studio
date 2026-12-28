# M-07 — Lưu & tải lịch sử hội thoại

## Đã làm

- Migration `app/core/database/migrations/0003_history.sql`: bảng `conversations`
  (id, title, created_at, updated_at) và `messages` (id, conversation_id FK CASCADE,
  role, content, created_at) + index `idx_messages_conversation_id`.
- Package mới `app/core/internal/history/` (`Repository`), theo đúng pattern của
  `app/core/internal/connections/`:
  - `CreateConversation(title) (Conversation, error)`
  - `ListConversations() ([]Conversation, error)` — sắp theo `updated_at DESC`.
  - `GetConversation(id) (ConversationDetail, error)` — trả `ErrNotFound` nếu không có.
  - `SaveMessage(conversationID, role, content) (Message, error)` — cập nhật
    `conversations.updated_at`, trả `ErrNotFound` nếu conversationID không tồn tại.
- Type mới trong `app/core/pkg/types/types.go` ↔ `app/ui/src/shared/types.ts`:
  `Conversation`, `Message`, `ConversationDetail`. Không cần thêm event (không có
  push event, chỉ IPC request/response dạng bind method).
- Bind IPC trên `App` (`app/core/app.go`): `ListConversations`, `GetConversation`,
  `SaveMessage`.

## Quyết định tự chọn

- Lộ trình chỉ liệt kê 3 IPC method (`ListConversations`, `GetConversation`,
  `SaveMessage`), không có `CreateConversation` riêng. Để UI có thể bắt đầu một
  hội thoại mới chỉ bằng `SaveMessage` (không cần gọi thêm IPC tạo conversation),
  `App.SaveMessage` tự tạo conversation mới khi `conversationId == 0` (title lấy
  từ 80 ký tự đầu của content). `history.Repository` vẫn có `CreateConversation`
  export riêng cho test/dùng nội bộ nếu cần sau này.
- Không sửa `app/ui/` vì đây là hạng mục BE thuần (theo mô tả lộ trình).

## Kiểm tra

- `go build ./internal/... ./pkg/...`, `go vet`, `go test ./internal/... ./pkg/...`: pass.
- `golangci-lint run ./internal/... ./pkg/...`: 0 issues.
- `go build ./...` (bao gồm `main`) lỗi sẵn có từ trước (`frontend/dist` chưa được
  `wails build` sinh ra) — không liên quan tới thay đổi của M-07.

## Cần đồng bộ wiki sau (do chạy `--batch`)

- `wiki/pages/kien-truc-ky-thuat.md`: ghi nhận package `app/core/internal/history/`
  và các type `Conversation`/`Message`/`ConversationDetail` vào mục kiến trúc IPC.
- `docs/lo-trinh.md`: đánh dấu `M-07` thành `✅` khi gộp vào `master`.
