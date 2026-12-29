# Bằng chứng: T-01 — Icon khay hệ thống (system tray)

## File thêm/sửa

- `app/core/go.mod`/`go.sum`: thêm `github.com/energye/systray v1.0.3`.
- `app/core/internal/tray/tray.go` — `WindowController{Show, Quit}`, `menuClicker{Click(fn func())}` (phần tối thiểu của `*systray.MenuItem`, API thư viện là callback-based chứ không phải channel như dự kiến ban đầu ở plan.md, đã sửa lại plan cho khớp), `WireMenu(show, quit menuClicker, ctrl WindowController)` gán đúng callback, `Run(ctrl WindowController)` gọi `systray.Run` thật.
- `app/core/internal/tray/tray_test.go` — 2 test dùng `mockMenuItem`/`mockController`.
- `app/core/main.go` — `appWindowController{win, app}` với `Show()` gọi `win.Restore()+Show()+Focus()`, `Quit()` gọi `app.Quit()`; `go tray.Run(&appWindowController{...})` trước `app.Run()`.

## Test case (T003)

```
TestWireMenu_HienUngDungGoiDungHamKhoiPhuc — click mục "Hiện ứng dụng" → ctrl.Show() được gọi, ctrl.Quit() không bị gọi nhầm
TestWireMenu_ThoatHanGoiDungHamThoat        — click mục "Thoát hẳn" → ctrl.Quit() được gọi, ctrl.Show() không bị gọi nhầm
```

Kết quả: `go test -tags gtk3 ./internal/tray/...` → 2/2 pass. Không cần icon tray thật/display thật — toàn bộ test chạy bằng mock `menuClicker`.

## T005 — build/vet/lint toàn bộ

```
go build -tags gtk3 ./...                              → không lỗi
go build -tags gtk3 -o /tmp/sora-test-build .           → build binary thật thành công (SC-001)
go test -tags gtk3 ./...                                → toàn bộ package PASS
go vet -tags gtk3 ./...                                 → không lỗi
golangci-lint run --build-tags gtk3 . ./internal/tray/...  → 0 issues
```

**SC-001/SC-002 đạt**.

## FR → kết quả

- FR-001 (khởi tạo icon khay khi start): `go tray.Run(...)` gọi trong `main.go` trước `app.Run()`.
- FR-002 (menu đúng 2 mục): `systray.AddMenuItem("Hiện ứng dụng", "")` + `systray.AddMenuItem("Thoát hẳn", "")` trong `Run`.
- FR-003/FR-004 (đúng callback cho từng mục): `TestWireMenu_HienUngDungGoiDungHamKhoiPhuc`/`TestWireMenu_ThoatHanGoiDungHamThoat`.

## Ghi chú (ngoài phạm vi, theo spec)

- Icon tray thật hiện đúng trên GUI thật (Windows/macOS/Linux) chưa verify được trong môi trường cloud (không display thật) — cần máy thật, đã ghi trong spec "Ngoài phạm vi"/"Trường hợp biên".
