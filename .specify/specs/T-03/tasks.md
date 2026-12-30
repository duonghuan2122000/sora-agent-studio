# Tasks: T-03 — Khôi phục cửa sổ từ tray (double-click icon)

- [X] T001 Thêm hàm `WireDoubleClick(ctrl WindowController) func(systray.IMenu)` vào `app/core/internal/tray/tray.go`, gọi `systray.SetOnDClick(WireDoubleClick(ctrl))` trong `Run`
- [X] T002 [P] Viết test `TestWireDoubleClick_GoiDungHamKhoiPhuc` trong `app/core/internal/tray/tray_test.go` (mock `WindowController`, gọi closure trả về từ `WireDoubleClick`, kiểm `ctrl.showCalled`)
- [X] T003 Chạy `go build -tags gtk3 ./internal/...` và `go test -tags gtk3 ./internal/tray/...`; ghi `.specify/specs/T-03/evidence/testcases.md` (gộp log tổng kết, không cần chụp ảnh — hạng mục không có UI, không có đổi giao diện)
