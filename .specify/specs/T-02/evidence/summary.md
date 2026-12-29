# Bằng chứng: T-02 — Ẩn thay vì thoát khi đóng cửa sổ

## File sửa

- `app/core/internal/tray/tray.go`: thêm `closeCanceller{Cancel()}` (phần tối thiểu của `*application.WindowEvent`) và `HandleClosing(e closeCanceller, hide func())` — `e.Cancel()` rồi `hide()`.
- `app/core/internal/tray/tray_test.go`: `TestHandleClosing_ChanDongVaAnCuaSo` dùng `mockCloseCanceller`.
- `app/core/main.go`: `win.OnWindowEvent(events.Common.WindowClosing, func(e *application.WindowEvent) { tray.HandleClosing(e, func() { win.Hide() }) })` sau khi tạo `win`, trước `app.Run()`.

## Test case (T002)

```
TestHandleClosing_ChanDongVaAnCuaSo — gọi HandleClosing với mock canceller + hàm ẩn giả → canceller.Cancel() được gọi (đóng mặc định bị chặn) và hàm ẩn được gọi
```

Không cần window/app Wails thật — test chạy hoàn toàn bằng mock, theo đúng FR-001/SC-001.

FR-002 (Thoát hẳn vẫn gọi đúng Quit, không qua WindowHide) không cần code mới/test mới: nhánh "Thoát hẳn" (`appWindowController.Quit`, từ `T-01`, đã có 2 test `TestWireMenu_ThoatHanGoiDungHamThoat`) hoàn toàn độc lập với event `WindowClosing` — không đi qua `HandleClosing` nên tự nhiên không bị ảnh hưởng.

Kết quả: `go test -tags gtk3 ./internal/tray/...` → 3/3 pass (2 `WireMenu` cũ từ T-01 + 1 `HandleClosing` mới).

## T004 — build/vet/lint

```
go build -tags gtk3 ./...                                   → không lỗi
go build -tags gtk3 -o /tmp/sora-test-build .                → build binary thật thành công (SC-001)
go test -tags gtk3 ./...                                     → toàn bộ package PASS
go vet -tags gtk3 ./...                                      → không lỗi
golangci-lint run --build-tags gtk3 . ./internal/tray/...   → 0 issues
```

**SC-001/SC-002 đạt**.

## FR → kết quả

- FR-001 (chặn đóng mặc định + ẩn cửa sổ): `TestHandleClosing_ChanDongVaAnCuaSo`.
- FR-002 (Thoát hẳn vẫn thoát thật, không qua WindowHide): thiết kế tách nhánh — `appWindowController.Quit` (T-01) không liên quan tới `HandleClosing`/`WindowClosing` event.

## Ghi chú (ngoài phạm vi, theo spec)

- Hành vi bấm X thật trên GUI thật (Windows/macOS/Linux) chưa verify bằng mắt — cần máy thật, đã ghi trong spec "Ngoài phạm vi"/"Trường hợp biên".
