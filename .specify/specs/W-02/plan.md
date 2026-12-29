# Kế hoạch kỹ thuật: W-02 — Migrate khung app sang Wails v3

**Mã PBI**: W-02 · **Chế độ**: đủ (Giờ = 4, BE đơn làn)

## File sẽ sửa

- `app/core/go.mod`, `go.sum`: đổi `wails/v2` → `wails/v3 v3.0.0`, `go mod tidy`.
- `app/core/main.go`: viết lại theo mẫu v3 (`application.New`, `Services`, `Assets`, cửa sổ, `Run`).
- `app/core/app.go`: đổi struct `App` (`ctx` → `app *application.App`), `NewApp(app)`, `startup` → `ServiceStartup`, 5 chỗ `EventsEmit` → `Event.Emit`, `SelectFiles`/`ExportMarkdownFile` → `Dialog`.
- `app/core/app_test.go`, `app_export_test.go`: KHÔNG sửa (test dựng `&App{...}` không qua startup → cần `app` nil-safe).

## Quyết định kỹ thuật

- Giữ **một** service `App` (không tách theo domain) để không đổi hợp đồng và giảm diff; tách service là việc sau này.
- `NewApp` nhận `*application.App`; `main.go` tạo `application.New` trước rồi truyền vào, đăng ký bằng `application.NewService(app)` trong `Services`.
- Cửa sổ: `app.Window.NewWithOptions(application.WebviewWindowOptions{Title, Width:1024, Height:768, BackgroundColour: application.NewRGBA(27,38,54,255)})`.
- Assets: `application.Options.Assets = application.AssetOptions{Handler: application.AssetFileServerFS(assets)}`, giữ `//go:embed all:frontend/dist`.
- Dialog: v3 mặc định không cho chọn file → set `CanChooseFiles: true`, `AllowsMultipleSelection: true`.
- `wails.json` (schema v2) giữ nguyên đến W-04.

## Rủi ro

- `ServiceStartup` nhận `ctx` thay cho `startup(ctx)`; không còn `runtime.*` nên không cần lưu ctx.
- Test `wails3 dev`/GUI thật có thể không chạy trên Linux cloud; đánh dấu khi báo cáo.
- Sau W-02, FE vẫn gọi binding v2 (`wailsjs/`) → chạy app thật sẽ lỗi cho đến khi W-03 xong; tiêu chí "app chạy được qua wails3 dev" của lộ trình phụ thuộc W-03.
