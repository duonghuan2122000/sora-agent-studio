# Kế hoạch: T-03 — Khôi phục cửa sổ từ tray (double-click icon)

## File sẽ sửa

- `app/core/internal/tray/tray.go`: thêm hàm `WireDoubleClick(ctrl WindowController) func(systray.IMenu)` — trả về closure gọi `ctrl.Show()`, cùng pattern với `WireMenu` (nhận interface, không phụ thuộc trạng thái systray thật) để test bằng mock. Gọi `systray.SetOnDClick(WireDoubleClick(ctrl))` trong `Run`.
- `app/core/internal/tray/tray_test.go`: thêm test `TestWireDoubleClick_GoiDungHamKhoiPhuc` theo đúng pattern `TestWireMenu_HienUngDungGoiDungHamKhoiPhuc` (mock `WindowController`, gọi closure trả về, kiểm `showCalled`).

## Quyết định kỹ thuật

- Không đổi `WindowController` interface, không đổi `WireMenu` — chỉ thêm 1 hàm mới cạnh nó.
- Double-click gọi lại đúng `ctrl.Show()` — cùng hành vi khôi phục với menu "Hiện ứng dụng" (đã có từ `T-01`: `win.Restore()+win.Show()+win.Focus()` trong `main.go`), không viết logic khôi phục riêng.
- "Không lỗi khi cửa sổ đã hiện sẵn" dựa vào `Restore()/Show()/Focus()` của Wails vốn an toàn khi gọi lại (đã đúng từ T-01) — không thêm kiểm tra trạng thái ẩn/hiện ở tầng này.
- `systray.SetOnDClick` là hàm package-level (không phải method trên `*systray.MenuItem`) nên không đi qua interface `menuClicker` — test chỉ cho `WireDoubleClick` (hàm thuần trả về closure), không test việc gọi `systray.SetOnDClick` thật (cần icon tray thật, không khả thi trong môi trường cloud — như đã làm với `Run`/`systray.Run` ở T-01).

## Rủi ro

- `main.go`/package `main` không build/test được trong môi trường cloud do thiếu GTK3/WebKit2GTK dev headers (giới hạn đã biết, xem `wiki/pages/moi-truong-thi-cong.md`) — chỉ xác nhận bằng cách build/test `internal/tray` độc lập, không đụng main.go (không cần sửa main.go cho hạng mục này vì `Run` đã nhận `ctrl WindowController` sẵn).
