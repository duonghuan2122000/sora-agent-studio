---
title: Migration Wails v2 → v3 (làn W)
date: 2026-12-29
tags: [wails, migration, v3, lo-trinh-v2]
sources: [lo-trinh-v2.md]
---

# Migration Wails v2 → v3 (làn W)

Tổng hợp từ `.specify/specs/W-01/checklist-migration.md` (hạng mục `W-01`, lộ trình v2). Xem bối cảnh quyết định ở [[kien-truc-ky-thuat]] (mục "Tách biệt Core ↔ UI"). Nguồn checklist: migration guide chính thức Wails (`wails.io/migration/v2-to-v3/`) — trang web trả 403 khi tải tự động, nên đọc bản gốc qua clone repo `wailsapp/wails` (`docs/mpress/content/migration/v2-to-v3.md`).

## Vì sao migrate

Package updater chính thức (làn `U`) chỉ có ở `github.com/wailsapp/wails/v3/pkg/updater`. Wails v3.0.0 đã là bản ổn định (không còn alpha) cho Windows/macOS/Linux. v2 và v3 dùng import path khác nhau nên **chạy song song được** trong lúc migrate; v2 vẫn được Wails bảo trì các bản vá nghiêm trọng.

## Thay đổi API chính (đã xác nhận từ guide)

| Khía cạnh | v2 | v3 |
|---|---|---|
| Khởi tạo app | `wails.Run(&options.App{Title, Width, Height, Bind, AssetServer, OnStartup, ...})` — 1 lệnh gộp | Tách 3 bước: `application.New(application.Options{Name, Services, Assets})` → `app.Window.NewWithOptions(application.WebviewWindowOptions{Title, Width, Height})` → `app.Run()` |
| Bind method cho FE | `Bind: []interface{}{app}` — 1 struct `App` | `Services: []application.Service{application.NewService(&MyService{})}` — có thể nhiều service theo domain |
| Context trong struct bind | Field `ctx context.Context` + `startup(ctx)` lưu lại | Không cần `ctx` lưu field; nếu cần gọi app/window thì inject `app *application.App` qua constructor; init tùy chọn qua `ServiceStartup(ctx, opts) error` |
| Emit event | `runtime.EventsEmit(ctx, "name", data)` | `app.Event.Emit("name", data)` — gọi trên đối tượng app, bỏ `ctx` |
| Nghe event (FE) | `wailsjs/runtime` — `EventsOn`/`EventsEmit` | gói npm `@wailsio/runtime` — `Events.On`/`Events.Emit` |
| Binding sinh ra cho FE | `wailsjs/go/main/App` (theo package/struct Go) | thư mục `bindings/<app>/<tên-service>` (theo tên service) — CLI `wails3 generate bindings` |
| Dialog chọn file | `runtime.OpenFileDialog(ctx, runtime.OpenDialogOptions{...})` | `app.Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{...}).PromptForSingleSelection()` |
| Thoát app | `runtime.Quit(ctx)` | `app.Quit()` |
| System tray | Không có sẵn trong v2 (project dự tính dùng `energye/systray`) | **Có sẵn built-in**: `app.SystemTray.New()`, `.SetIcon()`, `.SetLabel()`, `.SetMenu()` — không cần thư viện ngoài nữa |
| `go.mod` | `github.com/wailsapp/wails/v2 v2.17.4` | `github.com/wailsapp/wails/v3 v3.0.0`, yêu cầu `go 1.25.0`+ |
| `wails.json` | Field phẳng (`frontend:install`, `frontend:build`...) | Lồng trong object `frontend: {dir, install, build, dev, devServerUrl}` |
| CLI | `wails build`, `xvfb-run wails dev` | `wails3 build`, `wails3 dev`, `wails3 generate bindings` |

## Chưa xác nhận — cần tra khi thi công `W-02`/`W-03`

Guide tổng quan không đủ chi tiết cho các điểm sau (không suy đoán, tra API reference v3 lúc code):

- Field `application.WebviewWindowOptions` tương đương `BackgroundColour` (v2).
- API chọn **nhiều** file (`OpenMultipleFilesDialog` v2 — guide chỉ có ví dụ chọn 1 file).
- API Save dialog (`SaveFileDialog` v2 — guide không có ví dụ Save, chỉ có Open).
- Tên chính xác method Show/Hide/Unminimise trên đối tượng `window` (cần cho làn `T` — tray/notification).
- Cách test service không cần app thật (thay guard `ctx == nil` hiện có trong `app/core/app.go`).
- Đường dẫn import `bindings/...` cụ thể (phụ thuộc tên service sẽ đặt ở `W-02`).
- Lệnh cài CLI `wails3`.

## Hợp đồng IPC phải giữ nguyên

Toàn bộ 18 method bind hiện có trong `app/core/app.go` (`Greet`, `ListConnections`, `SaveConnection`, `DeleteConnection`, `SetDefaultConnection`, `TestConnection`, `ListRemoteModels`, `ListConversations`, `GetConversation`, `SaveMessage`, `SendMessage`, `GetSetting`, `SaveSetting`, `UploadFile`, `SelectFiles`, `GetOrConvert`, `AnalyzeHighlights`, `ExportMarkdownFile`) phải giữ nguyên tên/chữ ký/kiểu trả về khi chuyển sang service v3 — chỉ đổi *cách đăng ký*, không đổi hợp đồng IPC (theo `CLAUDE.md`).

## Trạng thái thi công

- `W-01` (checklist, không sửa code) — **✅ xong**.
- `W-02` (migrate `app/core/app.go` sang API v3), `W-03` (sinh lại binding FE), `W-04` (cập nhật tài liệu) — chưa làm; xem `docs/lo-trinh-v2.md` mục "Làn mới `W`".
