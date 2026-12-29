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
