# Kế hoạch triển khai: T-01 — Icon khay hệ thống

## File sẽ thêm/sửa

- `app/core/go.mod`/`go.sum`: thêm `github.com/energye/systray` (đã `go get`).
- `app/core/internal/tray/tray.go` (mới):
  - `type WindowController interface { Show(); Quit() }` — tách khỏi `*application.App`/`*application.WebviewWindow` thật để test không cần app Wails/display thật.
  - `type menuClicker interface { Click(fn func()) }` — phần tối thiểu của `*systray.MenuItem` (API `energye/systray` là callback-based: `item.Click(fn func())`, không phải channel).
  - `func WireMenu(show, quit menuClicker, ctrl WindowController)`: gán `show.Click(ctrl.Show)`, `quit.Click(ctrl.Quit)` — phần logic test được bằng mock `menuClicker`.
  - `func Run(ctrl WindowController)`: gọi `systray.Run(onReady, func(){})`; trong `onReady` tạo 2 `systray.AddMenuItem` rồi gọi `WireMenu`. Không icon file thật (dùng icon rỗng/mặc định của lib) — việc chọn icon đẹp để sau, không chặn hạng mục.
- `app/core/internal/tray/tray_test.go` (mới): test `WireMenu` bằng mock `menuClicker`/`WindowController` (gọi `fn()` thủ công thay click chuột thật).
- `app/core/main.go`: thêm `type appWindowController struct{ win *application.WebviewWindow; app *application.App }` với `Show()` gọi `win.Restore(); win.Show(); win.Focus()`, `Quit()` gọi `app.Quit()`; gọi `go tray.Run(&appWindowController{...})` sau khi tạo window, trước `app.Run()`.
- `.specify/specs/T-01/evidence/summary.md`.

## Quyết định kỹ thuật chính

1. Tách `WireMenu` (logic thuần, nhận channel) khỏi `systray.Run`/`AddMenuItem` thật — test được bằng channel giả lập, không cần icon/display thật (môi trường cloud chỉ Linux, không GUI thật).
2. `appWindowController` đặt trong `main.go` (không export, không cần test riêng — chỉ là 2 lời gọi API Wails có sẵn, không có logic rẽ nhánh) thay vì thêm vào `tray` package, giữ `tray` package không phụ thuộc `application` (dễ test, đúng nguyên tắc "mỗi làn sở hữu file riêng").
3. `tray.Run` chạy trong goroutine riêng từ `main.go` vì `systray.Run` là hàm blocking.

## Rủi ro / điểm cần chú ý

- Icon tray thật hiện đúng trên Windows/macOS/Linux chỉ verify được bằng máy thật (ghi trong spec "Ngoài phạm vi") — môi trường Claude Code cloud không có display thật để test bằng mắt.
