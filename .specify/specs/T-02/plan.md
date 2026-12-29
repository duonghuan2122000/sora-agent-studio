# Kế hoạch triển khai: T-02 — Ẩn thay vì thoát khi đóng cửa sổ

## File sẽ thêm/sửa

- `app/core/internal/tray/tray.go`: thêm `closeCanceller interface { Cancel() }` (phần tối thiểu của `*application.WindowEvent`) và `HandleClosing(e closeCanceller, hide func())` — gọi `e.Cancel()` rồi `hide()`. Tách khỏi `*application.WindowEvent`/`*application.WebviewWindow` thật để test bằng mock.
- `app/core/internal/tray/tray_test.go`: thêm test `HandleClosing` với mock `closeCanceller` + cờ `hidden bool`.
- `app/core/main.go`: sau khi tạo `win`, gọi `win.OnWindowEvent(events.Common.WindowClosing, func(e *application.WindowEvent) { tray.HandleClosing(e, func() { win.Hide() }) })`.

## Quyết định kỹ thuật chính

1. Đặt `HandleClosing` trong `internal/tray` (cùng package `WireMenu`/`WindowController` từ `T-01`) — cùng chủ đề "ẩn/hiện/thoát cửa sổ qua tray", tránh rải logic ra nhiều package cho một nhóm hành vi liên quan.
2. API Wails v3 thật dùng: `WebviewWindow.OnWindowEvent(events.Common.WindowClosing, cb)`, `WindowEvent.Cancel()`, `WebviewWindow.Hide()` — khác (nhưng tương đương) so với API v2 ghi trong lộ trình (`OnBeforeClose`/`runtime.WindowHide`), vì `app/core` đã migrate sang Wails v3.
3. Không cần sửa gì ở nhánh "Thoát hẳn" (`appWindowController.Quit`, đã có từ `T-01`) — nó độc lập hoàn toàn với `WindowClosing` event, tự nhiên thoả FR-002 mà không cần thêm code.

## Rủi ro / điểm cần chú ý

- Xác minh hành vi X thật trên GUI thật chỉ làm được bằng máy thật (ghi trong spec "Ngoài phạm vi").
