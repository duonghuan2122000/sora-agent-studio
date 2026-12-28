# spec.md

**Mã PBI**: X-03
**Hạng mục lộ trình**: X-03

## Mô tả
Hạng mục lộ trình X-03: Spike đóng gói Linux (nền tảng duy nhất verify được trong
môi trường cloud, xem `cong-nghe.md` mục 0): `wails build` ra binary Linux, chạy bằng
`xvfb-run` kiểm tra khởi động/thoát sạch, DB SQLite tạo đúng chỗ (thư mục user data).

- Phạm vi: BE. Ước lượng: 3 giờ. Phụ thuộc: M-08 (✅).
- Tiêu chí xong: ghi lại lệnh build, nơi lưu DB, và các vướng mắc vào `cong-nghe.md`;
  ghi rõ build Windows/macOS **chưa** được verify ở đây, cần làm riêng trên máy thật
  tương ứng.

Phạm vi chỉ gồm đúng hạng mục này (spike/verify, không viết code nghiệp vụ mới): cài
`wails` CLI trong container, `wails build` cho Linux, chạy binary qua `xvfb-run`, xác
nhận khởi động không lỗi và thoát sạch khi nhận SIGTERM, xác nhận `app.db` + master
key được tạo ở `~/.config/sora-agent-studio/` (hàm `appDBPath`/`appMasterKeyPath` đã
có sẵn ở `app/core/app.go`, không cần sửa).

Không có điểm cần làm rõ — dùng chế độ gọn (plan + tasks viết chung một lượt).
