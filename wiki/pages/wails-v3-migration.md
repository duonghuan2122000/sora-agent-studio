---
title: Migration Wails v2 → v3 (làn W)
date: 2026-12-29
tags: [wails, migration, v3, lo-trinh-v2]
sources: [lo-trinh-v2.md]
---

# Migration Wails v2 → v3 (làn W)

Tổng hợp từ `.specify/specs/W-01/checklist-migration.md` + `.specify/specs/W-02/` (hạng mục `W-01`, `W-02`, lộ trình v2). Xem bối cảnh quyết định ở [[kien-truc-ky-thuat]] (mục "Tách biệt Core ↔ UI"). Nguồn checklist `W-01`: migration guide chính thức Wails (`wails.io/migration/v2-to-v3/`) — trang web trả 403 khi tải tự động, nên đọc bản gốc qua clone repo `wailsapp/wails` (`docs/mpress/content/migration/v2-to-v3.md`). `W-02` đã migrate thật `app/core` sang v3.0.0 và chạy được `wails3 build`/`wails3 dev` — các điểm dưới đây đã cập nhật theo code thật, không còn suy đoán từ guide tổng quan.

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

## Đã xác nhận thêm từ `W-02` (đọc source thật `wailsapp/wails/v3@v3.0.0`, không còn suy đoán)

- `BackgroundColour` ở v3: field `application.WebviewWindowOptions.BackgroundColour` kiểu `application.RGBA{Red, Green, Blue, Alpha uint8}`, dựng bằng `application.NewRGBA(r,g,b,a)`.
- Chọn **nhiều** file: `app.Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{CanChooseFiles: true, AllowsMultipleSelection: true}).PromptForMultipleSelection()` (trả `([]string, error)`).
- Save dialog: `app.Dialog.SaveFileWithOptions(&application.SaveFileDialogOptions{Filename: ...}).PromptForSingleSelection()` (trả `(string, error)`) — field tên `Filename`, không phải `DefaultFilename` như v2.
- Test không cần app thật: service struct (`App`) chỉ cần field `app *application.App` — khi dựng bằng `&App{...}` (không gọi `NewApp`), `app` tự nil; guard `if a.app == nil { return }` ở các hàm emit event hoạt động y hệt guard `ctx == nil` cũ, không cần mock gì thêm.
- Đường dẫn binding: `wails3 generate bindings -d <thư-mục>` — flag `-d` tùy chỉnh được, mặc định `frontend/bindings`; project trỏ `-d ../ui/bindings` (FE ở `app/ui`, không phải `frontend/`).
- CLI `wails3`: `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0` — môi trường này cần `GOFLAGS=-tags=gtk3` khi install (xem mục môi trường dưới), vì CLI cũng link cùng package `application` cần GTK.
- Show/Hide/Unminimise trên `window`: `WebviewWindow` có `Show() Window`, `Hide() Window`, `UnMinimise()`, `Restore()`, `Focus()`, `Close()` (đọc từ `pkg/application/webview_window.go`) — **vẫn chưa dùng thật** (thuộc làn `T`, chưa thi công), nhưng tên hàm đã xác nhận nên `T-02`/`T-03` không cần tra lại.
- `Quit`: `app.Quit()` (method trên `*application.App`, không nhận tham số) — khớp guide.

## Môi trường: cần GTK3 + WebKit2GTK 4.1, không phải GTK4

Wails v3 mặc định build với GTK4 + WebKitGTK 6.0 (`pkg-config` tìm `gtk4`, `webkitgtk-6.0`). Container cloud của dự án này (và máy build Linux thực tế hiện tại) chỉ có GTK3 + WebKit2GTK 4.1 — **phải build với tag `gtk3`** (`go build -tags gtk3 ./...`, `wails3 build -tags gtk3`), cần cài thêm `libgtk-3-dev` + `libwebkit2gtk-4.1-dev` (apt) nếu máy chưa có. Không có gì trong `docs/lo-trinh-v2.md` yêu cầu đổi sang GTK4 — môi trường cloud/Linux vẫn dùng GTK3 như trước (giống v2).

## Hợp đồng IPC phải giữ nguyên

Toàn bộ 18 method bind hiện có trong `app/core/app.go` (`Greet`, `ListConnections`, `SaveConnection`, `DeleteConnection`, `SetDefaultConnection`, `TestConnection`, `ListRemoteModels`, `ListConversations`, `GetConversation`, `SaveMessage`, `SendMessage`, `GetSetting`, `SaveSetting`, `UploadFile`, `SelectFiles`, `GetOrConvert`, `AnalyzeHighlights`, `ExportMarkdownFile`) phải giữ nguyên tên/chữ ký/kiểu trả về khi chuyển sang service v3 — chỉ đổi *cách đăng ký*, không đổi hợp đồng IPC (theo `CLAUDE.md`).

## Cấu trúc build v3 (`app/core/build/`, `app/core/Taskfile.yml`)

`W-02` scaffold lại `app/core/build/` + `app/core/Taskfile.yml` bằng `wails3 init` (chạy ở thư mục tạm rồi copy, không chạy `init` đè lên project thật) rồi chỉnh cho khớp layout hiện có:

- Mọi `dir: frontend` trong `build/Taskfile.yml` → `dir: ../ui` (frontend source thật nằm ở `app/ui`, là thư mục anh em của `app/core`, không phải thư mục con `frontend/` như scaffold mặc định giả định). `app/core/frontend/dist` vẫn giữ nguyên làm đích `go:embed` (Vite `app/ui/vite.config.ts` đã build ra đúng `../core/frontend/dist` từ trước, không đổi).
- Binding sinh ra trỏ `-d ../ui/bindings` (chưa nối import FE — việc đó thuộc `W-03`).
- **Bỏ hẳn** `build/android/` và các file `.go` của `build/ios/` (`main_ios.go`, `app_options_ios.go`, `app_options_default.go`): các file này có build tag `!ios`/`android` nên vẫn bị Go compile trên Linux, gây lỗi `function main is undeclared in the main package` khi chạy `go build ./...`. Lý do bỏ: dự án chỉ nhắm Windows/macOS/Linux (không có mục tiêu mobile trong `docs/nghiep-vu.md`/`docs/cong-nghe.md`). Xoá `build/docker/` (server-mode, không dùng).
- `app/ui/package.json` thêm script `"build:dev": "vite build --mode development"` — pipeline dev của v3 gọi `npm run build:dev`, script này không tồn tại trước đó (chỉ có `build` chạy kèm `vue-tsc --noEmit`).
- `build/config.yml` → `dev_mode.executes[0].cmd` đổi thành `wails3 build DEV=true EXTRA_TAGS=gtk3` (mặc định `DEV=true` không tự thêm tag `production`/`gtk3` nào, nên `wails3 dev` sẽ lỗi thiếu GTK4 nếu không truyền `EXTRA_TAGS`).
- Chạy `wails3 task common:update:build-assets` sau khi sửa `build/config.yml` (mục `info:` — company/product name...) để các asset (`Info.plist`, `windows/info.json`, manifest) dùng đúng tên dự án thay vì placeholder mặc định của scaffold.

Kết quả: `wails3 build -tags gtk3` và `xvfb-run -a wails3 dev` (không cần truyền `-tags`, đã cấu hình sẵn trong `config.yml`) đều chạy được, app sống ổn định, binding sinh đúng 18 Methods/11 Models/1 Service khớp `App` thật.

## Binding FE v3 (`app/ui/bindings/`, `W-03`)

`W-03` sinh binding v3 thật qua `wails3 task common:generate:bindings` (chạy ở `app/core`, output `-d ../ui/bindings` đã cấu hình từ `W-02`), thay hẳn `app/ui/wailsjs/` cũ (đã xoá):

- Hàm IPC import từ `app/ui/bindings/sora-agent-studio/core/app` (namespace theo tên service `App`, không còn `go/main/App` kiểu v2). Đủ 18/18 method, không đổi tên/chữ ký.
- Model dùng `app/ui/bindings/sora-agent-studio/core/pkg/types/models.ts` — field tên giống hệt `shared/types.ts` (không còn class `convertValues` như v2, chỉ là interface phẳng).
- **Khác biệt kiểu quan trọng**: mọi slice Go (`[]T`) sinh ra kiểu TS `T[] | null` (JSON `null` khi nil/rỗng) — nghiêm hơn v2. Chuẩn hoá bằng `?? []` ngay tại điểm gọi IPC trong composable (`ListConnections`, `ListConversations`, `ListRemoteModels`, `SelectFiles`, `GetConversation().messages`, `ModelConnection.availableModels`), không đổi `shared/types.ts` (vẫn không-null, đúng hợp đồng dùng chung).
- **Event đổi API**: `wailsjs/runtime` cũ có hàm rời `EventsOn(name, cb)`, callback nhận thẳng payload. `@wailsio/runtime@3.0.0` gộp vào namespace `Events` — `Events.On(name, cb)`, callback nhận `WailsEvent<{name, data, sender}>` (payload nằm ở `.data`, không nhận thẳng). Dự án bọc `ev.data` ngay trong composable (`useChat.ts`, `useSessionFiles.ts`), không đổi tên hằng số event (`shared/events.ts` giữ nguyên).
- Test mock đổi theo: `vi.mock('../../bindings/sora-agent-studio/core/app', ...)` thay `vi.mock('../../wailsjs/go/main/App', ...)`; mock `@wailsio/runtime` phải trả về `{ Events: { On: ... } }` (namespace), không phải export rời; helper `emit()` trong test gọi callback với `{ name, data: payload }` để khớp đúng shape `WailsEvent` thật.

## Trạng thái thi công

- `W-01` (checklist, không sửa code) — **✅ xong**.
- `W-02` (migrate `app/core/app.go` + scaffold `build/` sang v3) — **✅ xong**.
- `W-03` (sinh lại binding FE, nối import thật vào `app/ui`) — **✅ xong**.
- `W-04` (cập nhật tài liệu `CLAUDE.md`/`cong-nghe.md`) — chưa làm; xem `docs/lo-trinh-v2.md` mục "Làn mới `W`".
