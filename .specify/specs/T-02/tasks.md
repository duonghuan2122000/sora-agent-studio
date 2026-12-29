# Danh sách task: T-02

- [x] T001 Thêm `closeCanceller`, `HandleClosing` vào `app/core/internal/tray/tray.go`
- [x] T002 Thêm test `HandleClosing` vào `app/core/internal/tray/tray_test.go`
- [x] T003 Sửa `app/core/main.go`: `win.OnWindowEvent(events.Common.WindowClosing, ...)` gọi `tray.HandleClosing`
- [x] T004 Chạy `go build -tags gtk3 ./...` + `go test -tags gtk3 ./...` + `go vet -tags gtk3 ./...` + `golangci-lint run --build-tags gtk3 . ./internal/tray/...`
- [x] T005 Ghi bằng chứng vào `.specify/specs/T-02/evidence/summary.md`
