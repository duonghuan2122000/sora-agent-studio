# wiki-note — X-03

- Đã làm: spike đóng gói Linux — cài `wails` CLI, `wails build -tags webkit2_41`,
  chạy binary qua `xvfb-run` + SIGTERM, xác nhận thoát sạch và DB SQLite tạo đúng
  chỗ. Không sửa code Go/Vue (hàm tạo DB path đã có sẵn từ trước).
- File chính: `docs/cong-nghe.md` (mục 0, đoạn "Đóng gói/binary Linux đã kiểm chứng
  (X-03)"); bằng chứng ở `.specify/specs/X-03/evidence/build.log` và
  `run-test.log`.
- Quyết định/quy tắc mới:
  - Cài `wails` CLI trong môi trường cloud bằng
    `go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.4` (khớp `go.mod`).
  - `wails doctor` báo sai thiếu `libwebkit` dù `libwebkit2gtk-4.1-dev` đã cài —
    bỏ qua cảnh báo này khi làm hạng mục khác cần `wails doctor`.
  - DB SQLite + master key: `~/.config/sora-agent-studio/app.db` và `master.key`
    (đã implement từ trước ở `app/core/app.go` hàm `appDBPath`/`appMasterKeyPath`).
- Trang wiki nên cập nhật: `wiki/pages/moi-truong-thi-cong.md` (thêm bước cài
  `wails` CLI + lưu ý `wails doctor` false negative) và `wiki/pages/kien-truc-ky-thuat.md`
  (ghi vị trí lưu DB thật trên Linux).
