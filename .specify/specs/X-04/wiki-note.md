# Wiki note: X-04 — Spike mã hoá SQLite tại rest

- Đã làm: Spike (không code) đánh giá 3 phương án mã hoá toàn bộ file SQLite tại rest, ghi kết luận vào `docs/cong-nghe.md` mục 9.
- File chính bị sửa: `docs/cong-nghe.md` (mục 9 — Bảo mật dữ liệu tại rest).
- Quyết định/quy tắc mới:
  - SQLCipher: loại — xung đột CGO với driver `modernc.org/sqlite` đang dùng, kéo lại cross-compile toolchain mà `X-03` đã né.
  - Mã hoá tầng file hệ điều hành (mở/đóng DB): không khuyến nghị tự xây — rủi ro mất bảo vệ khi crash/mất điện, trùng lặp OS disk encryption có sẵn.
  - Mã hoá riêng từng cột nhạy cảm theo pattern `S-08` (tái dùng `internal/crypto`, AES-256-GCM): khuyến nghị, khả thi.
  - Đề xuất tách hạng mục thi công thật: `X-04a` (mã hoá nội dung chat), `X-04b` (mã hoá nội dung file đã convert) — chưa tạo trong spike này.
- Trang wiki nên cập nhật: `wiki/pages/kien-truc-ky-thuat.md` (mục bảo mật/SQLite) và có thể `wiki/pages/lo-trinh-va-lan.md` nếu `X-04a`/`X-04b` được thêm vào lộ trình sau này.
