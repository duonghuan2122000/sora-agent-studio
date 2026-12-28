# Plan: X-04 (chế độ gọn — spike, không code nghiệp vụ)

File sửa: `docs/cong-nghe.md` (mục 9 — Bảo mật dữ liệu tại rest), `.specify/specs/X-04/wiki-note.md`.

Quyết định kỹ thuật chính:
- SQLCipher: loại, vì xung đột CGO với `modernc.org/sqlite` + kéo lại cross-compile toolchain mà `X-03` đã né.
- Mã hoá tầng OS khi mở/đóng DB: loại, rủi ro mất dữ liệu khi crash + trùng lặp OS disk encryption có sẵn.
- Mã hoá cột mở rộng theo `S-08`: khuyến nghị — tái dùng `internal/crypto`, không đổi driver/build.

Rủi ro/BR liên quan: `lo-trinh.md` mục 1 (dữ liệu nhạy cảm không mặc định plaintext), `S-08` (pattern mã hoá cột đã có).

Không có task code — spike chỉ đọc/so sánh + ghi kết luận.
