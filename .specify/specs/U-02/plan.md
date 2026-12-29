# Kế hoạch triển khai: U-02 — Workflow GitHub Actions build đa nền tảng

## File sẽ thêm

- `.github/workflows/release.yml` (mới) — `workflow_dispatch` + input `version` tuỳ chọn, 3 job `build-linux`/`build-macos`/`build-windows` chạy trên `ubuntu-latest`/`macos-latest`/`windows-latest`.
- `.specify/specs/U-02/evidence/summary.md`.

## Quyết định kỹ thuật chính

1. Mỗi job tự resolve version: nếu input `version` rỗng, đọc từ `scripts/version.sh` (Linux/macOS, bash có sẵn) hoặc `Get-Content VERSION` (Windows runner dùng PowerShell mặc định — `scripts/version.sh` là bash, không chạy thẳng trên `windows-latest` nếu không có Git Bash shell; dùng `shell: bash` cho step đó để tái dùng `scripts/version.sh` trên cả 3 OS, vì GitHub-hosted Windows runner có sẵn Git Bash).
2. Cài `wails3` CLI mỗi job qua `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0` (khớp version Go module dùng ở `W-02`), Go 1.26 qua `actions/setup-go`, Node qua `actions/setup-node` (cho `npm install` frontend).
3. Job Linux cần gói hệ thống `libgtk-3-dev libwebkit2gtk-4.1-dev` (apt) và build với `-tags gtk3`, theo `wiki/pages/wails-v3-migration.md`.
4. Build inject version qua `-ldflags "-X main.version=${VERSION}"` (quy ước đã có từ `U-01`).
5. Mỗi job `actions/upload-artifact@v4` với tên `sora-agent-studio-<os>`, path tới binary output (`app/core/bin/...`).
6. Verify tại chỗ bằng `actionlint` nếu cài được, fallback `python3 -c "import yaml; yaml.safe_load(...)"` để chắc cú pháp YAML hợp lệ (không chạy thật workflow trên GitHub trong phiên này — đúng Giả định trong spec).

## Rủi ro / điểm cần chú ý

- Không thể chạy thật 3 job trên GitHub Actions trong môi trường cloud này — chỉ validate YAML tĩnh (SC-001/SC-002/SC-003 đọc lại cấu trúc file).
- Tên output binary theo Taskfile hiện tại (`app/core/bin/sora-agent-studio[.exe]` cho Linux/Windows qua `wails3 build`, macOS tạo `.app` bundle) — path upload-artifact phải khớp đúng, ghi rõ trong workflow comment.
