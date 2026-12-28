# plan.md — X-03

File thêm/sửa:
- `docs/cong-nghe.md` (mục 0): ghi lệnh build Linux đã kiểm chứng, nơi lưu DB, vướng mắc.
- `.specify/specs/X-03/evidence/`: log build + log chạy thử (bằng chứng).
- Không sửa code Go/Vue — `appDBPath`/`appMasterKeyPath` đã có sẵn từ trước, đúng yêu cầu.

Quyết định kỹ thuật chính:
- Cài `wails` CLI bằng `go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.4`
  (khớp version trong `go.mod`), thêm `$(go env GOPATH)/bin` vào `PATH`.
- `wails doctor` báo thiếu `libwebkit` dù `libwebkit2gtk-4.1-dev` đã cài sẵn (false
  negative của doctor, không phải thiếu gói thật) — bỏ qua cảnh báo, build thẳng.
- Build: `wails build -tags webkit2_41` (tag bắt buộc trên Ubuntu 24.04 theo ghi chú
  N-01 có sẵn trong `cong-nghe.md`).
- Verify khởi động/thoát: chạy binary qua `xvfb-run -a <binary>`, gửi SIGTERM sau vài
  giây, kiểm tra tiến trình thoát (không crash/panic, không treo).
- Verify DB: xoá `~/.config/sora-agent-studio/` trước khi chạy, kiểm tra `app.db` +
  `master.key` được tạo lại sau khi chạy.

Rủi ro/BR liên quan: build/test Windows/macOS không thực hiện được trong môi trường
cloud (chỉ Linux) — ghi rõ trong `cong-nghe.md`, không đánh dấu đã verify phần đó.
