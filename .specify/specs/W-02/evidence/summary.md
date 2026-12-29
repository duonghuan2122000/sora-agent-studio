# Bằng chứng W-02 (tóm tắt)

Môi trường: Go 1.27.5, Wails v3.0.0 (module + CLI `wails3` v3.0.0), cài thêm `libgtk-3-dev` + `libwebkit2gtk-4.1-dev` (Linux, apt).

| Kiểm tra | Lệnh | Kết quả |
|---|---|---|
| Build | `go build -tags gtk3 ./...` (trong `app/core`) | PASS |
| Test | `go test -tags gtk3 ./...` | PASS (toàn bộ package, không sửa file test) |
| Vet | `go vet -tags gtk3 ./...` | PASS |
| Lint | `golangci-lint run --build-tags gtk3 ./...` | 11 lỗi, đều ở `internal/connections`, `internal/files`, `internal/parser` (có sẵn, không thuộc `app.go`/`main.go`) |
| Chạy app | `wails3 dev -config ./build/config.yml` | CHƯA CHẠY ĐƯỢC: thiếu `build/config.yml` và Taskfile v3; task v3 hard-code `dir: frontend` trong khi FE ở `app/ui` |

Ghi chú:
- Build cần tag `gtk3`: mặc định Wails v3 dùng GTK4/WebKitGTK 6.0; môi trường này có GTK3/WebKit2GTK 4.1 (cùng môi trường như v2).
- `frontend/dist` là placeholder cục bộ, gitignored, chỉ để `go:embed` compile.

## Cập nhật sau khi scaffold `build/` v3 (T012)

Đã scaffold `app/core/build/` + `app/core/Taskfile.yml` theo cấu trúc Wails v3 (dựa trên `wails3 init` ở thư mục tạm), chỉnh mọi `dir: frontend` → `dir: ../ui` (frontend thực nằm ở `app/ui`, không phải thư mục con `frontend/`), đổi output binding sang `app/ui/bindings` (`-d ../ui/bindings`), xoá `build/android` + `build/docker` + file `.go` scaffold của `build/ios` (project chỉ nhắm Windows/macOS/Linux, không có mobile target — các file `.go` không build tag đúng khiến `go build ./...` lỗi "function main is undeclared"). Chạy `wails3 task common:update:build-assets` để các asset (Info.plist, info.json, manifest) dùng đúng thông tin project thay vì placeholder mặc định của scaffold.

| Kiểm tra | Lệnh | Kết quả |
|---|---|---|
| Build (CLI dự án) | `go build -tags gtk3 ./...` | PASS |
| Test | `go test -tags gtk3 ./...` | PASS |
| Vet | `go vet -tags gtk3 ./...` | PASS |
| Build qua Wails | `wails3 build -tags gtk3` (trong `app/core`) | PASS — sinh binding, build frontend thật (`npm run build`), build binary Go ra `bin/sora-agent-studio` |
| Chạy app thật | `xvfb-run -a ./bin/sora-agent-studio` (20s) | Chạy ổn định, không crash; chỉ có cảnh báo DRI3/EGL quen thuộc trong Xvfb không GPU (giống v2 trước đây) |

Môi trường: cài thêm CLI `wails3` v3.0.0 (`go install .../cmd/wails3@v3.0.0` với `GOFLAGS=-tags=gtk3`).

`bin/`, `.task/` và `app/ui/bindings/` (binding v3 tạm sinh, chưa nối FE — thuộc `W-03`) không commit; đã thêm `bin`, `.task` vào `app/core/.gitignore`.

## Xác nhận `wails3 dev` chạy được (T012, hoàn tất)

Sau khi thêm `EXTRA_TAGS=gtk3` vào `build/config.yml` (`dev_mode.executes` — mục build chặn mặc định không có tag `production` nên cần truyền tag riêng cho dev) và thêm script `build:dev` vào `app/ui/package.json` (v3 dev pipeline gọi `npm run build:dev`, script này trước đó không tồn tại):

```
xvfb-run -a wails3 dev   # trong app/core
```

- Build binding: 18 Methods, 11 Models, 1 Service — khớp đúng 18 method bind thật của `App` (không lệch, xác nhận migration Go đúng).
- Build Go (`-tags gtk3`) ra `bin/sora-agent-studio`, chạy nền.
- Vite dev server khởi động (`vite --port 9245 --strictPort`).
- Cả 2 tiến trình (`bin/sora-agent-studio`, `vite`) sống ổn định liên tục >120 giây (poll mỗi 20s), không crash, chỉ dừng khi chủ động kill.

→ Tiêu chí "app chạy được qua `wails3 dev` (dùng `xvfb-run`)" của `docs/lo-trinh-v2.md` **đạt**.
