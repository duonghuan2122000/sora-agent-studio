# Danh sách task: U-01

- [x] T001 Tạo file `VERSION` ở root chứa `0.1.0`
- [x] T002 Tạo `scripts/version.sh` đọc và in nội dung `VERSION`, `chmod +x`
- [x] T003 Sửa `app/core/main.go`: thêm `var version = "dev"`, xử lý cờ `--version`/`-version` in version rồi exit, log version khi khởi động bình thường
- [x] T004 Build thử: `cd app/core && go build -ldflags "-X main.sora-agent-studio/core.version=$(cat ../../VERSION)" ...` — xác nhận đúng package path, build ra binary
- [x] T005 Chạy `./<binary> --version` xác nhận in đúng `0.1.0`; chạy không cờ xác nhận không crash (log version rồi tiếp tục bình thường, có thể gửi SIGTERM sau vài giây vì không có display thật)
- [x] T006 Đổi tạm `VERSION` thành giá trị khác, build lại, xác nhận `--version` phản ánh đúng số mới (SC-002), rồi đặt lại `0.1.0`
- [x] T007 Ghi bằng chứng vào `.specify/specs/U-01/evidence/summary.md`
