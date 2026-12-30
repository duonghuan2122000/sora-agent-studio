# Tasks: T-04 — Theo dõi trạng thái ẩn/hiện cửa sổ để thông báo

- [X] T001 Sửa 7 lời gọi `GetConversation` lệch chữ ký trong `app/core/app_test.go` (bug có sẵn từ `PG-01`, phát hiện khi `app/core` build/test được lần đầu trong môi trường này)
- [X] T002 Thêm `ReplyNotifier`, field `windowHidden atomic.Bool`/`replyNotifier ReplyNotifier`, `SetWindowHidden`, `SetReplyNotifier`, `previewText`, `notifyIfHidden` vào `app/core/app.go`; gọi `a.notifyIfHidden(...)` trong `SendMessage` trước `emitChatStreamDone`
- [X] T003 [P] Viết test trong `app/core/app_test.go`: cửa sổ ẩn → notifier gọi đúng 1 lần kèm đúng `conversationID`/preview cắt ngắn; cửa sổ hiện → không gọi; mặc định (chưa `SetWindowHidden`) → không gọi; `previewText` cắt đúng theo rune
- [X] T004 Nối `main.go`: giữ biến `coreApp`, gọi `coreApp.SetWindowHidden(true)` trong hide callback (`tray.HandleClosing`) và `coreApp.SetWindowHidden(false)` trong `appWindowController.Show()`
- [X] T005 Chạy `go build -tags gtk3 ./...` và `go test -tags gtk3 ./...` (toàn bộ, kể cả package `main` nay build được); ghi `.specify/specs/T-04/evidence/testcases.md`
