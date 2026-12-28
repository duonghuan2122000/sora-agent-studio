# tasks.md — X-03

- [x] T001 Cài `wails` CLI khớp version `go.mod` (`go install .../wails/v2/cmd/wails@v2.17.4`), xác nhận `wails doctor`/`wails version` chạy được.
- [x] T002 `wails build -tags webkit2_41` trong `app/core`, lưu log vào `.specify/specs/X-03/evidence/build.log`.
- [x] T003 [Test] Chạy binary qua `xvfb-run -a <binary>`, gửi SIGTERM sau vài giây, xác nhận không crash/panic/treo; lưu log vào `.specify/specs/X-03/evidence/run-test.log`.
- [x] T004 [Test] Xoá `~/.config/sora-agent-studio/` trước khi chạy, xác nhận `app.db` + `master.key` được tạo lại đúng chỗ sau khi chạy (log chung T003).
- [x] T005 [Bằng chứng] Ghi lệnh build, đường dẫn DB, và vướng mắc (`wails doctor` báo sai `libwebkit`) vào `docs/cong-nghe.md` mục 0.
- [x] T006 Ghi `.specify/specs/X-03/wiki-note.md` (chế độ `--batch`).
