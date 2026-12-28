# Spec: X-04 — Spike mã hoá file SQLite tại rest

**Mã PBI**: X-04
**Hạng mục lộ trình**: X-04
**Loại**: Spike (nghiên cứu/đánh giá) — giới hạn 3 giờ, không phải code nghiệp vụ.

## Phạm vi

Đánh giá phương án mã hoá tại rest cho **toàn bộ** file SQLite cục bộ (lịch sử chat,
nội dung file người dùng đã nạp/convert) — ngoài phạm vi cột `api_key` đã xử lý ở `S-08`
(AES-256-GCM theo cột, xem `app/core/internal/crypto/crypto.go`).

Phương án cần so sánh:
1. SQLCipher (fork SQLite3, cần CGO).
2. Mã hoá tầng file hệ điều hành (mã hoá/giải mã nguyên file DB khi app mở/đóng).
3. Mã hoá riêng từng cột nhạy cảm theo pattern `S-08`, mở rộng ra các cột khác thay vì mã hoá cả file.

Phụ thuộc: `X-03` (✅ — đã verify build Linux, biết driver `modernc.org/sqlite`, pure Go, không CGO).

## Tiêu chí xong

Ghi kết luận (khả thi hay không, đánh đổi hiệu năng/độ phức tạp, ảnh hưởng tới driver SQLite
đang chọn) vào `docs/cong-nghe.md` mục bảo mật dữ liệu. Nếu kết luận khả thi → đề xuất tách
hạng mục thi công thật `X-04a`/`X-04b`… Không tự tạo các hạng mục đó trong spike này (ngoài
phạm vi 3 giờ).

## Ngoài phạm vi

- Không code triển khai mã hoá thật.
- Không đổi driver SQLite đang dùng.
- Không sửa `docs/lo-trinh.md` / `wiki/` (chạy `--batch`, ghi `wiki-note.md` thay thế).
