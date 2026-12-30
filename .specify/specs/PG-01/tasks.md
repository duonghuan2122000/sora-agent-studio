# Tasks: PG-01 — Phân trang lịch sử hội thoại (BE)

- [X] T001 Thêm `HasMore bool` vào `types.ConversationDetail` trong `app/core/pkg/types/types.go`, mirror sang `app/ui/src/shared/types.ts`
- [X] T002 Đổi `Repository.GetConversation` trong `app/core/internal/history/history.go` nhận `beforeMessageID int64, limit int`: `limit<=0` không giới hạn (ASC, giữ hành vi cũ); `limit>0` lấy DESC `limit+1` dòng (có `id<beforeMessageID` nếu có), tính `HasMore`, cắt về `limit`, đảo lại ASC
- [X] T003 [P] Viết test `go test` trong `app/core/internal/history/history_test.go`: hội thoại >20 tin nhắn → trang đầu đúng 20 + `HasMore=true`; trang tiếp theo đúng thứ tự; hội thoại ≤20 → đủ toàn bộ + `HasMore=false`; hết tin nhắn cũ hơn → rỗng + `HasMore=false`
- [X] T004 Đổi `App.GetConversation` trong `app/core/app.go`: nhận `beforeMessageID int64, limit int`, ép `limit=20` khi `limit<=0`, gọi repository tương ứng
- [X] T005 Đổi call site nội bộ `a.history.GetConversation(userMsg.ConversationID)` (luồng `SendMessage`, `app/core/app.go`) thành `a.history.GetConversation(userMsg.ConversationID, 0, 0)` (không giới hạn, giữ nguyên ngữ cảnh đầy đủ cho model)
- [X] T006 Regenerate Wails bindings (`wails3 generate bindings -f "-tags gtk3" -ts` trong `app/core`, copy sang `app/ui/bindings`), sửa `app/ui/src/composables/useChat.ts` (`loadConversation` gọi `GetConversation(id, 0, 0)`) và mock liên quan trong test FE nếu vỡ
- [X] T007 Chạy `go test ./...` (trong `app/core`), `vitest run`, `vue-tsc --noEmit`, `eslint .` (trong `app/ui`); ghi `.specify/specs/PG-01/evidence/testcases.md` + log tổng kết
