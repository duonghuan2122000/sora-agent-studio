# Kế hoạch: T-05 — Gửi OS notification khi có câu trả lời mới

## File sẽ thêm/sửa

- `app/core/go.mod`/`go.sum`: thêm `github.com/gen2brain/beeep` (đã `go get`, build/chạy thử `beeep.Notify` qua `go run` thành công trong môi trường này — pure Go trên Linux qua D-Bus, không cần CGO).
- `app/core/internal/notify/notify.go` (mới): `Send(conversationID int64, title, message string) error` gửi notification qua `beeep.Notify`, lưu lại `conversationID` (biến `atomic.Int64` cấp package); `WindowController interface{ Show() }` (tối giản, không import `internal/tray` để tránh phụ thuộc chéo — `appWindowController` thật đã có sẵn method `Show()` khớp); `OnClick(ctrl WindowController, emitFocus func(conversationID int64)) func()` trả về closure gọi `ctrl.Show()` rồi `emitFocus(conversationID đã lưu)` — cùng pattern thuần/testable với `tray.WireMenu`/`WireDoubleClick`.
- `app/core/pkg/events/events.go` + `app/ui/src/shared/events.ts`: thêm hằng số `FocusConversation`/`FOCUS_CONVERSATION` = `"focus:conversation"` (hợp đồng mới cho `T-06`, chưa có logic FE tiêu thụ ở hạng mục này).
- `app/core/pkg/types/types.go` + `app/ui/src/shared/types.ts`: thêm `FocusConversationEvent{ ConversationID int64 }`/`FocusConversationEvent{ conversationId: number }` làm payload.
- `app/core/main.go`: `coreApp.SetReplyNotifier(...)` gọi `notify.Send(conversationID, "sora-agent-studio — câu trả lời mới", preview)`, bỏ qua lỗi theo FR-002; giữ `coreApp` sẵn có từ `T-04` để phát `events.FocusConversation` khi cần (xem "Giới hạn" dưới).

## Quyết định kỹ thuật

- `beeep.Notify` là best-effort — lỗi bị bỏ qua (log, không propagate) đúng FR-002, không làm `SendMessage` fail.
- Preview/tiêu đề lấy nguyên từ `ReplyNotifier` (đã cắt ngắn ở `T-04`), không xử lý thêm.
- `OnClick` tách thuần để unit test bằng mock `WindowController` + mock `emitFocus`, không cần notification server thật — đúng tiêu chí "giả lập click → đúng thứ tự gọi".

## Giới hạn (quan trọng, không bỏ qua im lặng)

`beeep.Notify` **không cung cấp callback click cross-platform** (API chỉ "fire-and-forget": gửi xong là xong, không trả về handle để lắng nghe tương tác). Có cách làm việc này trên Linux riêng lẻ (dùng trực tiếp `esiqveland/notify` — khai báo "default action" + lắng nghe signal D-Bus `ActionInvoked`), nhưng: (1) hành vi click-trên-thân-thông-báo có kích hoạt "default action" hay không **khác nhau giữa các desktop environment** (GNOME/KDE/XFCE...), không kiểm chứng được trong môi trường cloud này (không có notification server/desktop thật); (2) Windows (Toast Activation qua COM) và macOS (`NSUserNotificationCenter` delegate) cần API hoàn toàn khác, ngoài khả năng `beeep`.

→ Hạng mục này implement **đúng phần lõi testable**: gửi notification thật (FR-001/002, hoạt động thật trên cả 3 nền tảng theo tài liệu `beeep`) + hàm xử lý click `OnClick` thuần, đúng logic, có unit test (khớp tiêu chí xong đã viết trong `docs/lo-trinh-v2.md`: "giả lập click notification → đúng thứ tự gọi"). **Việc nối `OnClick` với một click thật trên notification OS thật** (cần API riêng từng nền tảng, cần máy thật + desktop thật để verify) **để lại cho khi có máy thật** — cùng kiểu giới hạn đã chấp nhận ở `X-03` (đóng gói Windows/macOS). Ghi rõ trong `evidence/testcases.md`, không đánh dấu phần đó `✅` ngầm.

## Rủi ro

- Vì giới hạn trên, `events.FocusConversation` được định nghĩa (hợp đồng cho `T-06`) nhưng **chưa có nơi nào thật sự phát nó** trong hạng mục này (không có click thật để trigger) — `T-06` vẫn làm được vì chỉ cần hợp đồng event đã chốt (`(hđ)` trong bảng phụ thuộc), không cần `T-05` phát event thật.
