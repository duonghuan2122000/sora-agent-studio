# Checklist migration Wails v2 → v3 (W-01)

**Nguồn đối chiếu**:
- Code hiện tại: `app/core/main.go`, `app/core/app.go`, `app/core/go.mod` (Wails v2.17.4), `app/ui/wailsjs/`.
- Migration guide chính thức, đọc toàn văn từ `docs/mpress/content/migration/v2-to-v3.md` trong repo `wailsapp/wails` (bản gốc tiếng Anh khớp trang `https://wails.io/migration/v2-to-v3/`, trang web trả 403 khi tải tự động nên lấy qua clone repo).

**Quy ước trạng thái**: `đã xác nhận` = có nguồn (guide hoặc code); `chưa xác nhận` = guide không đề cập trực tiếp, cần tra API reference v3 khi thi công `W-02`/`W-03`.

## 1. Entrypoint — `app/core/main.go`

| # | Hiện tại (v2) | Hướng v3 | Trạng thái | Nguồn |
|---|---|---|---|---|
| 1.1 | `err := wails.Run(&options.App{...})` một lệnh gộp cả tạo app + cửa sổ + chạy | Tách 3 bước: `app := application.New(application.Options{...})` → `app.Window.NewWithOptions(application.WebviewWindowOptions{...})` → `app.Run()` | đã xác nhận | Guide mục "Application Initialisation" + "Step 2" |
| 1.2 | Import `github.com/wailsapp/wails/v2`, `.../options`, `.../options/assetserver` | Import `github.com/wailsapp/wails/v3/pkg/application` (bỏ `options`/`assetserver` riêng) | đã xác nhận | Guide "Step 2" code mẫu |
| 1.3 | `Bind: []interface{}{app}` (1 struct `App` chứa mọi method) | `Services: []application.Service{application.NewService(&MyService{})}` — khuyến khích tách theo domain, có thể nhiều service | đã xác nhận | Guide mục "Bindings" + "Step 3" |
| 1.4 | `Title`, `Width`, `Height` truyền trong `options.App` (gộp với app) | Truyền trong `application.WebviewWindowOptions{...}` khi gọi `app.Window.NewWithOptions(...)` — tách khỏi `application.Options` (app) | đã xác nhận | Guide "v3" code mẫu mục Application Initialisation |
| 1.4b | `BackgroundColour: &options.RGBA{...}` | Không có ví dụ trực tiếp trong guide cho field này | chưa xác nhận | Guide không liệt kê field này — tra API reference `application.WebviewWindowOptions` khi làm `W-02` |
| 1.5 | `AssetServer: &assetserver.Options{Assets: assets}` (field riêng trong `options.App`) | `Assets: application.AssetOptions{Handler: application.AssetFileServerFS(assets)}` truyền trong `application.Options` (app), không còn ở cấp window | đã xác nhận | Guide "Step 2" v3 code mẫu |
| 1.5b | `//go:embed all:frontend/dist` | `//go:embed frontend/dist` (bỏ tiền tố `all:` trong ví dụ guide) | đã xác nhận (cần kiểm tra lại tác dụng của `all:` so với cấu trúc thật của `app/ui/dist` lúc thi công) | Guide "Step 2" |
| 1.6 | `OnStartup: app.startup` nhận `ctx context.Context`, lưu vào `a.ctx` | Không còn `OnStartup`/`ctx` kiểu v2. Khởi tạo qua `ServiceStartup(ctx context.Context, options application.ServiceOptions) error` trên từng service (tùy chọn, chỉ khai báo khi cần) | đã xác nhận | Guide mục "Bindings" + "Step 3" |
| 1.7 | `if err != nil { println("Error:", err.Error()) }` sau `wails.Run` | `err := app.Run(); if err != nil { panic(err) }` | đã xác nhận | Guide "Step 2" v3 code mẫu |
| 1.8 | `go.mod`: `github.com/wailsapp/wails/v2 v2.17.4` | `github.com/wailsapp/wails/v3 v3.0.0`; lệnh nâng cấp `go get github.com/wailsapp/wails/v3@latest && go mod tidy` | đã xác nhận | Guide "Step 1: Update Dependencies" |
| 1.9 | Không giới hạn Go version cụ thể trong `go.mod` hiện tại | `go.mod` v3 mẫu ghi `go 1.25.0` — cần nâng Go toolchain tối thiểu tương ứng trước khi migrate | đã xác nhận | Guide "Step 1" code mẫu `go.mod` |

## 2. Service pattern thay cho struct `App` — `app/core/app.go`

| # | Hiện tại | Hướng v3 | Trạng thái | Nguồn |
|---|---|---|---|---|
| 2.1 | `type App struct { ctx context.Context; ... }` (field `ctx` dùng xuyên suốt) | Service không cần field `ctx`; nếu cần gọi app/window thì lưu `app *application.App` qua constructor (dependency injection) | đã xác nhận | Guide mục "Bindings" |
| 2.2 | `func NewApp() *App` | `func NewMyService(app *application.App) *MyService { return &MyService{app: app} }`, đăng ký bằng `app.RegisterService(application.NewService(NewMyService(app)))` sau khi đã có biến `app` | đã xác nhận | Guide "Step 3" |
| 2.3 | Toàn bộ 18 method bind hiện có (`Greet`, `ListConnections`...`ExportMarkdownFile`) nằm chung 1 struct `App` | Giữ nguyên tên/chữ ký method (bắt buộc theo CLAUDE.md — không đổi hợp đồng IPC); có thể giữ nguyên 1 service duy nhất (không bắt buộc tách nhiều service) để giảm rủi ro ở `W-02` | đã xác nhận (yêu cầu giữ hợp đồng) / quyết định số lượng service để `W-02` quyết | Guide + CLAUDE.md |

## 3. Runtime calls trong `app/core/app.go`

| # | Gọi hiện tại | Vị trí | Hướng v3 | Trạng thái | Nguồn |
|---|---|---|---|---|---|
| 3.1 | `runtime.EventsEmit(a.ctx, events.ChatStreamChunk, ...)` | dòng 285 | `s.app.Event.Emit("ten-event", data)` — bỏ `ctx`, gọi trên đối tượng app lưu trong service | đã xác nhận | Guide mục "Events" + "Step 4" |
| 3.2 | `runtime.EventsEmit(a.ctx, events.ChatStreamDone, ...)` | dòng 294 | như 3.1 | đã xác nhận | như trên |
| 3.3 | `runtime.EventsEmit(a.ctx, events.ChatProcessingStep, ...)` | dòng 303 | như 3.1 | đã xác nhận | như trên |
| 3.4 | `runtime.EventsEmit(a.ctx, events.FileParsingStarted/Done, ...)` | dòng 407, 420, 427 | như 3.1 | đã xác nhận | như trên |
| 3.5 | `runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{...})` | dòng 438 (`SelectFiles`) | `app.Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{...})` rồi gọi `.PromptForSingleSelection()` (guide chỉ ví dụ chọn 1 file — cần tra API multi-select cho đúng `OpenMultipleFilesDialog`) | đã xác nhận (hướng), **chưa xác nhận** API multi-select chính xác | Guide mục "Feature Mapping → dialogs" |
| 3.6 | `runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{...})` | dòng 528 (`ExportMarkdownFile`) | Dự đoán hợp lý `app.Dialog.SaveFileWithOptions(...)` theo cùng mẫu `OpenFileWithOptions`, nhưng **guide không có ví dụ Save dialog cụ thể** | chưa xác nhận | Guide không liệt kê — tra API reference khi làm `W-02` |
| 3.7 | Field `ctx context.Context` trên `App` struct + guard `if a.ctx == nil` (dòng 29–47, 282, 291, 300) dùng để test không cần runtime thật | Service lưu `app *application.App`; cách giả lập "chưa khởi tạo" cho unit test (guard tương đương) không có trong guide — cần tự thiết kế ở `W-02`, có thể dùng interface/mock cho `app.Event`/`app.Dialog` | chưa xác nhận (phần unit test) | Guide không đề cập unit test; suy ra từ "Better testing" nhưng không có ví dụ cụ thể |
| 3.8 | `runtime.LogInfo`/`LogPrint` (chưa thấy dùng trong `app.go` hiện tại nhưng có ở `app/ui/wailsjs/runtime` phía FE) | `s.app.Logger.Info(...)` (phía BE); phía FE xem mục 5 | đã xác nhận (BE) | Guide "Step 4" |

**Chưa có trong code hiện tại nhưng sẽ cần khi làm làn `T` (tray/notification) sau này** — ghi nhận trước để `W-02` không bỏ sót hạ tầng cần thiết:

| # | Nhu cầu tương lai | Hướng v3 | Trạng thái | Nguồn |
|---|---|---|---|---|
| 3.9 | `runtime.WindowShow`/`WindowHide`/`WindowUnminimise` (dự kiến dùng ở `T-02`/`T-03`) | `window := app.Window.Current()` rồi gọi method trên `window` (ví dụ `window.SetTitle(...)` là ví dụ guide đưa; `Show`/`Hide`/`Unminimise` không có ví dụ cụ thể) | đã xác nhận (mẫu truy cập window), **chưa xác nhận** tên method Show/Hide/Unminimise chính xác | Guide mục "Runtime" + "Windows" |
| 3.10 | `runtime.Quit` (dự kiến `T-01`) | `app.Quit()` | đã xác nhận | Guide mục "Menus" ví dụ `app.Quit()` |
| 3.11 | System tray (chưa có trong v2, dự kiến `T-01`) | `systray := app.SystemTray.New()`, `systray.SetIcon(...)`, `systray.SetLabel(...)`, `systray.SetMenu(menu)` — **có sẵn built-in trong v3**, không cần thư viện ngoài (`energye/systray`) như dự kiến ban đầu ở `docs/lo-trinh-v2.md` T-01 | đã xác nhận | Guide mục "Feature Mapping → System Tray" (v2: "Not available in v2") |

## 4. Frontend — `app/ui/`

| # | Hiện tại | Hướng v3 | Trạng thái | Nguồn |
|---|---|---|---|---|
| 4.1 | `app/ui/wailsjs/go/main/App.js` / `.d.ts` — import kiểu `import { Greet } from '../wailsjs/go/main/App'` | Lệnh `wails3 generate bindings` sinh thư mục `bindings` (ví dụ `./bindings/changeme/myservice`) tổ chức theo **tên service**, không theo package/struct Go; thay mọi import `../wailsjs/go/main/App` bằng `./bindings/<app>/<tên-service-viết-thường>` | đã xác nhận | Guide mục "Frontend Bindings" + "Step 5" |
| 4.2 | `app/ui/wailsjs/runtime/` (`LogPrint`, `LogTrace`, `LogDebug`, và `EventsOn`/`EventsEmit` nếu composable dùng trực tiếp runtime FE) | Gói mới `@wailsio/runtime` (npm), ví dụ `import { Events } from '@wailsio/runtime'` rồi `Events.On(...)`/`Events.Emit(...)` | đã xác nhận | Guide "Step 5: Update Frontend → Update event handling" |
| 4.3 | Composables/views import `wailsjs` (`useChat.ts`, `useConnections.ts`, `useHighlights.ts`, `useSessionFiles.ts`, `useConversationHistory.ts`, `usePromptSettings.ts`, `HoiDapView.vue`, `HelloWorld.vue`, `AppShell.spec.ts`, `CaiDatView.spec.ts`...) | Sửa từng import sang đường dẫn `bindings/...` mới (đường dẫn thật phụ thuộc tên service đặt ở `W-02`) + sửa chỗ nào gọi `EventsOn`/`EventsEmit` sang `Events.On`/`Events.Emit` | đã xác nhận (hướng sửa), cần làm cụ thể ở `W-03` sau khi `W-02` đặt tên service | Guide + rà code hiện có |
| 4.4 | Tên sự kiện (`events.ts` — `EXAMPLE_EVENT`, `FILE_PARSING_STARTED`, `FILE_PARSING_DONE`...) | Tên chuỗi sự kiện giữ nguyên (API đổi, không phải tên sự kiện); phải khớp chính xác giữa `app.Event.Emit("x", ...)` (BE) và `Events.On("x", ...)` (FE) | đã xác nhận | Guide mục "Common Issues → Events not firing" nhấn mạnh tên phải khớp |

## 5. CLI, build & cấu hình

| # | Hiện tại | Hướng v3 | Trạng thái | Nguồn |
|---|---|---|---|---|
| 5.1 | `wails build`, `xvfb-run wails dev` (ghi trong `CLAUDE.md`) | `wails3 build`, `wails3 dev`, `wails3 generate bindings` | đã xác nhận | Guide "Test Commands" + "Step 5" |
| 5.2 | `app/core/wails.json` dạng v2 (`name`, `outputfilename`, `frontend:install`, `frontend:build`, `frontend:dev:watcher`, `frontend:dev:serverUrl`) | Cấu trúc lồng `frontend: { dir, install, build, dev, devServerUrl }` | đã xác nhận | Guide "Step 6: Update Configuration" (có ví dụ JSON đầy đủ trước/sau) |
| 5.3 | Cài CLI `wails3` | Chưa có hướng dẫn cài đặt CLI cụ thể (lệnh `go install ...`) trong đoạn guide đã đọc | chưa xác nhận | Guide không nêu lệnh cài CLI — tra trang "Installation" riêng khi thi công |
| 5.4 | Có thể chạy song song v2 và v3 | Được xác nhận hỗ trợ: "Can I run v2 and v3 side by side? Yes, they use different import paths" — khớp quy ước ở `docs/lo-trinh-v2.md` mục 3 ("song song `wails` v2 trong lúc migrate") | đã xác nhận | Guide "Common Questions" |
| 5.5 | v2 còn được bảo trì theo dự định ban đầu | Guide xác nhận: "Will v2 be maintained? Yes, v2 will receive critical updates" — không bắt buộc phải migrate gấp vì lý do v2 ngừng hỗ trợ | đã xác nhận | Guide "Common Questions" |

## 6. Checklist kiểm thử sau migrate (tham khảo cho `W-02`/`W-03`, lấy nguyên từ guide)

Theo guide, mục "Testing Migration → Checklist":

- [ ] Application starts without errors
- [ ] All bindings work
- [ ] Events are sent and received
- [ ] Windows open and close correctly
- [ ] Menus work (if applicable)
- [ ] Dialogs work (if applicable)
- [ ] System tray works (if applicable)
- [ ] Build process works
- [ ] Production build works

## 7. Tổng kết

**Đã xác nhận đầy đủ (có thể bắt tay vào `W-02` dựa thẳng vào các dòng này)**: 1.1, 1.2, 1.3, 1.4, 1.5, 1.5b, 1.6, 1.7, 1.8, 1.9, 2.1, 2.2, 2.3, 3.1–3.4, 3.8, 3.10, 3.11, 4.1, 4.2, 4.4, 5.1, 5.2, 5.4, 5.5.

**Chưa xác nhận — cần tra API reference v3 cụ thể lúc thi công `W-02`/`W-03`** (guide tổng quan không đủ chi tiết, không suy đoán thêm):
- 1.4b: field tương đương `BackgroundColour` trong `application.WebviewWindowOptions`.
- 3.5: API chọn **nhiều** file (guide chỉ có ví dụ chọn 1 file — `PromptForSingleSelection()`).
- 3.6: API Save dialog (`SaveFileDialog` v2) — guide không có ví dụ Save, chỉ có Open.
- 3.7: cách mock/test service không cần app thật (thay guard `ctx == nil` hiện có).
- 3.9: tên chính xác của method Show/Hide/Unminimise trên đối tượng `window`.
- 4.3: đường dẫn import `bindings/...` cụ thể — phụ thuộc tên service đặt ở `W-02` (chưa tồn tại).
- 5.3: lệnh cài CLI `wails3`.

**Không nằm trong phạm vi W-01**: không cài `wails3`, không sửa code `app/core`/`app/ui` — việc đó thuộc `W-02`/`W-03`. Các điểm "chưa xác nhận" ở trên nên được tra cứu đầu tiên khi bắt đầu `W-02`.
