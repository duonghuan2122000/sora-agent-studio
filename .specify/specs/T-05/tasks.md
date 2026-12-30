# Tasks: T-05 — Gửi OS notification khi có câu trả lời mới

- [X] T001 Thêm dependency `github.com/gen2brain/beeep` (`go get` trong `app/core`, đã chạy thử thành công)
- [X] T002 Tạo `app/core/internal/notify/notify.go`: `Send(conversationID int64, title, message string) error`, `WindowController`, `OnClick(ctrl WindowController, emitFocus func(int64)) func()`
- [X] T003 [P] Thêm `FocusConversation`/`FOCUS_CONVERSATION` vào `app/core/pkg/events/events.go` + `app/ui/src/shared/events.ts`, và `FocusConversationEvent` vào `app/core/pkg/types/types.go` + `app/ui/src/shared/types.ts`
- [X] T004 Nối `main.go`: `coreApp.SetReplyNotifier(func(conversationID int64, preview string) { _ = notify.Send(conversationID, "sora-agent-studio — câu trả lời mới", preview) })`
- [X] T005 [P] Viết test trong `app/core/internal/notify/notify_test.go`: `TestOnClick_GoiDungThuTuKhoiPhucRoiEmitFocus` (mock `WindowController`, mock `emitFocus`, kiểm thứ tự gọi + đúng `conversationID`)
- [X] T006 Chạy `go build -tags gtk3 ./...`, `go vet -tags gtk3 ./...`, `go test -tags gtk3 ./...`, `cd app/ui && vue-tsc --noEmit` (hợp đồng event mới); ghi `.specify/specs/T-05/evidence/testcases.md` kèm ghi rõ giới hạn click thật (xem plan.md)
