# Kế hoạch triển khai: U-01 — Nguồn phiên bản duy nhất (VERSION)

## File sẽ thêm/sửa

- `VERSION` (mới, root) — một dòng semver, ví dụ `0.1.0`.
- `scripts/version.sh` (mới) — đọc `VERSION` (resolve đường dẫn bằng `dirname "$0"` để chạy đúng từ bất kỳ cwd), in ra stdout, `chmod +x`.
- `app/core/main.go` — thêm `var version = "dev"` (ghi đè bằng `-ldflags "-X main.version=..."` khi build), xử lý cờ `--version`/`-version` in ra rồi `os.Exit(0)` trước khi khởi tạo `application.New`; log version ở mức info khi khởi động bình thường.
- `.specify/specs/U-01/evidence/summary.md` — bằng chứng build + chạy thử.

## Quyết định kỹ thuật chính

1. Không sửa `build/config.yml`/Taskfile scaffold do `wails3 init` sinh (framework-managed) — theo spec, chỉ cần binary tự báo version qua ldflags khi build tay bằng `go build`/`wails3 build -ldflags`.
2. `scripts/version.sh` chỉ đọc và in, không có logic validate semver phức tạp (ngoài phạm vi Giờ=1) — CI/build local tự chịu trách nhiệm dùng đúng.
3. Cờ `--version` xử lý thủ công bằng `os.Args` trước khi gọi `application.New` (đơn giản, không cần thêm thư viện CLI flag ngoài).

## Rủi ro / điểm cần chú ý

- `main.go` hiện không có logic đọc flag nào — thêm đoạn kiểm tra `os.Args[1]` tối giản, không ảnh hưởng luồng khởi động bình thường (không truyền cờ).
- Môi trường cloud không chạy được GUI thật, nhưng `--version` thoát trước khi tạo `application.New`/webview nên verify được bằng CLI thuần, không cần `xvfb-run`.
