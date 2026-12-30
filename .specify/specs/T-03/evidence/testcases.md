# Test case: T-03 — Khôi phục cửa sổ từ tray (double-click icon)

## T001/T002

- Thêm `WireDoubleClick(ctrl WindowController) func(systray.IMenu)` trong `internal/tray/tray.go`, gọi `systray.SetOnDClick(WireDoubleClick(ctrl))` trong `Run`.
- **`TestWireDoubleClick_GoiDungHamKhoiPhuc`**: gọi closure trả về từ `WireDoubleClick(mockController)` với `nil` → `ctrl.Show()` được gọi đúng 1 lần (`showCalled=true`), không gọi nhầm `Quit()`. **PASS**

## T003 — Build/test

```
go build -tags gtk3 ./internal/...   → qua, không lỗi
go test -tags gtk3 ./internal/tray/... -v
=== RUN   TestWireMenu_HienUngDungGoiDungHamKhoiPhuc
--- PASS
=== RUN   TestWireMenu_ThoatHanGoiDungHamThoat
--- PASS
=== RUN   TestWireDoubleClick_GoiDungHamKhoiPhuc
--- PASS
=== RUN   TestHandleClosing_ChanDongVaAnCuaSo
--- PASS
ok  	sora-agent-studio/core/internal/tray	0.004s
```

`go test -tags gtk3 $(go list ./... | grep -v '^sora-agent-studio/core$')` (sau `npm run build` dựng `frontend/dist`) — toàn bộ `ok`, không hồi quy gói nào khác.

Không có UI/giao diện thay đổi (hạng mục thuần BE, tray icon) nên không chụp ảnh bằng chứng — xác nhận qua unit test như trên, đúng pattern đã dùng cho `T-01`/`T-02` (test qua mock `WindowController`, không cần icon tray thật/display thật).

**Pass/Fail tổng thể**: PASS
