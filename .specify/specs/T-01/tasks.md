# Danh sách task: T-01

- [x] T001 `go get github.com/energye/systray` (đã làm, xác nhận trong `go.mod`)
- [x] T002 Tạo `app/core/internal/tray/tray.go`: `WindowController`, `WireMenu`, `Run`
- [x] T003 Tạo `app/core/internal/tray/tray_test.go`: test `WireMenu` với channel giả lập + mock controller
- [x] T004 Sửa `app/core/main.go`: `appWindowController`, gọi `go tray.Run(...)` trước `app.Run()`
- [x] T005 Chạy `go build -tags gtk3 ./...` + `go test -tags gtk3 ./...` + `go vet -tags gtk3 ./...` + `golangci-lint run --build-tags gtk3 . ./internal/tray/...`
- [x] T006 Ghi bằng chứng vào `.specify/specs/T-01/evidence/summary.md`
