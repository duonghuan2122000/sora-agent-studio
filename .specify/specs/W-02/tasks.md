# Danh sách task: W-02

- [x] T001 Đổi `app/core/go.mod` sang `github.com/wailsapp/wails/v3 v3.0.0`, `go mod tidy` (`app/core/go.mod`, `app/core/go.sum`)
- [x] T002 Viết lại `app/core/main.go`: `application.New`, `Services`, `Assets`, cửa sổ 1024×768 + màu nền, `Run` và xử lý lỗi `panic`
- [x] T003 Đổi struct `App` và `NewApp(app *application.App)` trong `app/core/app.go`
- [x] T004 Đổi `startup(ctx)` → `ServiceStartup(ctx, options) error` trong `app/core/app.go`
- [x] T005 Đổi 5 chỗ `runtime.EventsEmit` (ChatStreamChunk, ChatStreamDone, ChatProcessingStep, FileParsingStarted, FileParsingDone) → `a.app.Event.Emit` (`app/core/app.go`)
- [x] T006 Đổi `SelectFiles` → `a.app.Dialog.OpenFileWithOptions(...).PromptForMultipleSelection()` (`app/core/app.go`)
- [x] T007 Đổi `ExportMarkdownFile` → `a.app.Dialog.SaveFileWithOptions(...).PromptForSingleSelection()` (`app/core/app.go`)
- [x] T008 Đổi mọi `a.ctx == nil` → `a.app == nil` (`app/core/app.go`)
- [x] T009 Kiểm tra: `go build -tags gtk3 ./...`, `go test -tags gtk3 ./...`, `go vet -tags gtk3 ./...` trong `app/core` pass; không sửa `app_test.go`/`app_export_test.go`
- [ ] T010 Kiểm tra: `golangci-lint run` trong `app/core` — 11 lỗi có sẵn ở `internal/connections`, `internal/files`, `internal/parser` (không thuộc app.go/main.go; xử lý riêng)
- [x] T011 Ghi bằng chứng vào `.specify/specs/W-02/evidence/summary.md`; ghi rõ phần chưa chạy được (`wails3 dev`)
- [x] T012 Scaffold `app/core/build/` + `Taskfile.yml` v3 (từ `wails3 init`, chỉnh `dir: frontend` → `dir: ../ui`, bỏ `build/android`+`.go` của `build/ios` vì project không nhắm mobile), thêm `build:dev` script FE, xác nhận `wails3 dev` qua `xvfb-run` chạy ổn định >120s
