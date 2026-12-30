# Kế hoạch: T-04 — Theo dõi trạng thái ẩn/hiện cửa sổ để thông báo

## File sẽ sửa

- `app/core/app.go`: thêm field `windowHidden atomic.Bool` + `replyNotifier ReplyNotifier` vào `App` struct; type `ReplyNotifier func(conversationID int64, preview string)`; setter `SetWindowHidden(hidden bool)` và `SetReplyNotifier(fn ReplyNotifier)`; hàm thuần `previewText(s string, maxRunes int) string` (cắt theo rune, thêm "..." nếu cắt); gọi `a.notifyIfHidden(userMsg.ConversationID, clean)` ngay sau khi có `clean` (nội dung text đã parse) trong `SendMessage`, trước `emitChatStreamDone`.
- `app/core/app_test.go`: sửa 7 lời gọi `GetConversation` lệch chữ ký (lỗi biên dịch có sẵn từ trước, phát hiện khi môi trường cài được GTK3 dev packages và test package main lần đầu chạy được) + thêm test mới cho T-04.
- `app/core/main.go`: lưu biến `coreApp := NewApp(app)` (hiện đang gọi `NewApp(app)` ẩn danh ngay trong `RegisterService`), nối `appWindowController.Show()`/`tray.HandleClosing` hide callback để gọi `coreApp.SetWindowHidden(...)`.

## Quyết định kỹ thuật

- **Không dùng `a.app.Event.Emit`** (kênh đó phát cho FE qua IPC) — "tín hiệu nội bộ" là callback Go thuần (`ReplyNotifier`), theo đúng pattern `WindowController`/`closeCanceller` đã dùng ở làn `T` (interface/callback tối thiểu, test bằng mock, không cần runtime Wails thật). `T-05` sẽ gọi `SetReplyNotifier` để đăng ký hàm gửi OS notification thật.
- `windowHidden` dùng `atomic.Bool` (zero-value `false` = đang hiện, khớp giả định mặc định) — tránh mutex thừa cho 1 cờ bool, an toàn khi `SetWindowHidden` gọi từ callback UI khác goroutine với `SendMessage`.
- `notifyIfHidden` không làm gì nếu `replyNotifier == nil` — mặc định (chưa có `T-05`) không có gì xảy ra, giống các `emit*` khác khi `a.app == nil`.
- Đặt lời gọi `notifyIfHidden` sau khi `clean` (text đã join từ blocks) có sẵn và **trước** `emitChatStreamDone` — đảm bảo "câu trả lời đã hoàn tất hẳn, không phải đang stream dở" (SendMessage đã return giá trị cuối, không phải delta).
- `previewText`: cắt theo rune (tránh vỡ ký tự UTF-8 đa byte, cùng nguyên tắc đã áp dụng ở `H-01`), ngưỡng 120 rune, nối `"..."` nếu bị cắt.

## Fix đi kèm (phát hiện khi sửa, không phải tạo mới)

`app/core/app_test.go` gọi `a.history.GetConversation`/`a.GetConversation` với 1 tham số — lệch chữ ký 3 tham số từ `PG-01`. Lỗi này tồn tại từ khi `PG-01` merge nhưng chưa ai phát hiện vì package `main` (chứa `app_test.go`) không build/test được trong môi trường cloud do thiếu gói `libgtk-3-dev`/`libwebkit2gtk-4.1-dev`/`libsoup-3.0-dev` qua `apt-get` — các gói này **nay cài được** (`apt-get install` chạy thành công trong phiên này, khác với lần thử trước). Phải sửa trước khi có thể build/test `app/core` nói chung, kể cả cho T-04.

## Rủi ro

- `main.go` không có unit test (giới hạn chung của `package main` khi chứa `application.New` thật — vẫn build được nay nhưng phần nối `coreApp.SetWindowHidden` vào tray callback chỉ verify bằng đọc code, không test tự động được phần đó).
