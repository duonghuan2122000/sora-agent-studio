# Checklist migration Wails v2 → v3 (W-01)

**Nguồn đối chiếu**:
- Code hiện tại: `app/core/main.go`, `app/core/app.go`, `app/core/go.mod` (Wails v2.17.4), `app/ui/wailsjs/`.
- Migration guide chính thức `https://v3.wails.io/migration/v2-to-v3/` — **không đọc được (HTTP 403)**. Chỉ dùng các kết quả tìm kiếm dưới đây làm nguồn `đã xác nhận` (search snippet, không phải toàn văn guide).

**Quy ước trạng thái**: `đã xác nhận` = có nguồn cụ thể nêu ở cột Nguồn; `chưa xác nhận` = cần đối chiếu guide đầy đủ trước khi làm `W-02`.

## 1. Entrypoint — `app/core/main.go`

| # | Hiện tại (v2) | Hướng v3 | Trạng thái | Nguồn / ghi chú |
|---|---|---|---|---|
| 1.1 | `wails.Run(&options.App{...})` | `application.New(application.Options{...})` + `app.Run()` | đã xác nhận | Search snippet: "setup is no longer one call" |
| 1.2 | Import `github.com/wailsapp/wails/v2`, `.../options`, `.../options/assetserver` | Import `github.com/wailsapp/wails/v3/pkg/application` | đã xác nhận | Search snippet (import path v3) |
| 1.3 | `Bind: []interface{}{app}` | `Services: []application.Service{application.NewService(app)}` | đã xác nhận | Search snippet (`Services` + `application.NewService`) |
| 1.4 | `Title`, `Width`, `Height`, `BackgroundColour` (cấu hình cửa sổ) | Cấu hình qua window (`app.Window.New()` / options cửa sổ) | đã xác nhận (hướng); **chưa xác nhận** tên field chính xác | Search snippet (`app.Window.New()`) |
| 1.5 | `AssetServer: &assetserver.Options{Assets: assets}` | Cách gắn asset embed trong v3 | chưa xác nhận | Cần guide đầy đủ |
| 1.6 | `OnStartup: app.startup` (nhận `ctx`) | Hook khởi động của v3 (không còn `context.Context` theo kiểu v2?) | chưa xác nhận | Ảnh hưởng `app.go` dòng 29–47, `a.ctx` dùng ở các `runtime.*` |
| 1.7 | `err := wails.Run(...)`, `println("Error:", ...)` | Xử lý lỗi của `app.Run()` | chưa xác nhận | Cần guide |
| 1.8 | Go module: `github.com/wailsapp/wails/v2 v2.17.4` (`go.mod`) | `github.com/wailsapp/wails/v3` (`go get ...@latest` + `go mod tidy`) | đã xác nhận (lệnh) | Search snippet |
| 1.9 | Phiên bản Go | v3.0.0 yêu cầu **Go 1.26+** — kiểm tra `go` trong `app/core/go.mod` trước khi nâng | đã xác nhận (yêu cầu) / cần kiểm tra go.mod | Search snippet (release notes v3.0.0) |

## 2. Runtime calls trong `app/core/app.go`

| # | Gọi hiện tại | Vị trí | Hướng v3 | Trạng thái |
|---|---|---|---|---|
| 2.1 | `runtime.EventsEmit(a.ctx, events.ChatStreamChunk, ...)` | dòng 285 | Emit sự kiện qua đối tượng app v3 | chưa xác nhận (tên hàm) |
| 2.2 | `runtime.EventsEmit(a.ctx, events.ChatStreamDone, ...)` | dòng 294 | như 2.1 | chưa xác nhận |
| 2.3 | `runtime.EventsEmit(a.ctx, events.ChatProcessingStep, ...)` | dòng 303 | như 2.1 | chưa xác nhận |
| 2.4 | `runtime.EventsEmit(a.ctx, events.FileParsingStarted / FileParsingDone, ...)` | dòng 407, 420, 427 | như 2.1 | chưa xác nhận |
| 2.5 | `runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{...})` | dòng 438 (`SelectFiles`) | Dialog v3 | chưa xác nhận |
| 2.6 | `runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{...})` | dòng 528 (`ExportMarkdownFile`) | Dialog v3 | chưa xác nhận |
| 2.7 | Field `ctx context.Context` + `a.ctx == nil` guard (dòng 29–47, 282–300) | — | Thay bằng tham chiếu app v3 lưu lúc khởi động | chưa xác nhận (cần guide; search cho thấy service giữ ref app) |

**Ghi chú**: `ctx == nil` guard (dòng 282, 291, 300) là để test không cần runtime. Khi đổi sang v3 cần giữ hành vi này — xem `app_test.go`.

## 3. Method bind — giữ nguyên hợp đồng IPC (FR-003)

Các method phải giữ nguyên tên, chữ ký và kiểu trả về (đã kiểm tra trong `app/core/app.go`):

`Greet`, `ListConnections`, `SaveConnection`, `DeleteConnection`, `SetDefaultConnection`, `TestConnection`, `ListRemoteModels`, `ListConversations`, `GetConversation`, `SaveMessage`, `SendMessage`, `GetSetting`, `SaveSetting`, `UploadFile`, `SelectFiles`, `GetOrConvert`, `AnalyzeHighlights`, `ExportMarkdownFile`.

Trạng thái: giữ nguyên tên/chữ ký — **đã xác nhận là yêu cầu của dự án** (`CLAUDE.md`: không đổi hợp đồng IPC). Cách *đăng ký* bind đổi theo mục 1.3.

## 4. Frontend — `app/ui/`

| # | Hiện tại | Ảnh hưởng | Trạng thái |
|---|---|---|---|
| 4.1 | `app/ui/wailsjs/go/main/App.js`, `App.d.ts` (sinh bởi v2) | Binding phải sinh lại bằng `wails3 generate bindings`; đường dẫn output chưa xác nhận | chưa xác nhận (đường dẫn) |
| 4.2 | `app/ui/wailsjs/runtime/` (LogPrint, LogTrace, LogDebug…) | Runtime FE v3 có thể khác API | chưa xác nhận |
| 4.3 | Composables/views import `wailsjs` (`useChat.ts`, `useConnections.ts`, `useHighlights.ts`, `useSessionFiles.ts`, `useConversationHistory.ts`, `usePromptSettings.ts`, `HoiDapView.vue`, `HelloWorld.vue`…) | Sửa import nếu đường dẫn đổi (W-03) | chưa xác nhận |
| 4.4 | Sự kiện nghe ở FE (`app/ui/src/shared/events.ts`) | Tên sự kiện giữ nguyên; chỉ đổi cách đăng ký lắng nghe | chưa xác nhận |

## 5. CLI & build (FR-004)

| # | Hiện tại | Hướng v3 | Trạng thái |
|---|---|---|---|
| 5.1 | `wails build`, `xvfb-run wails dev` (`CLAUDE.md`) | `wails3` build/dev | chưa xác nhận (lệnh cụ thể) |
| 5.2 | `app/core/wails.json` | File cấu hình v3 có thể khác | chưa xác nhận |
| 5.3 | Cài CLI `wails3` | Lệnh cài | chưa xác nhận (không có CLI sẵn trên máy) |

## 6. Tổng kết

- Đã xác nhận: 1.1, 1.2, 1.3, 1.4 (hướng), 1.8, 1.9 (yêu cầu), 3 (giữ hợp đồng).
- Chưa xác nhận: 1.5, 1.6, 1.7, 2.1–2.7, 4.1–4.4, 5.1–5.3.
- **Để hoàn thành W-01** cần đọc đầy đủ `https://v3.wails.io/migration/v2-to-v3/` (hoặc dán nội dung guide vào hội thoại) rồi cập nhật các mục `chưa xác nhận`.
