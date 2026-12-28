# Đặc tả tính năng: Lưu & hiển thị lại danh sách model đã tải trong Cài đặt

**Mã PBI**: R-06
**Hạng mục lộ trình**: R-06
**Ngày tạo**: 2026-12-28
**Trạng thái**: Nháp (chế độ gọn, `--batch`)

## Mô tả tổng quan

`model_connections` hiện chỉ lưu `default_model_id`, không lưu cả bảng model đã tải qua
"Tải danh sách model" (S-05) — rời trang/mở lại app thì bảng model trống, không giống
prototype (`Settings.dc.html`: bảng model editable luôn hiện lại).

## Luồng chính

1. Tải danh sách model (S-05) → lưu kết nối (S-03).
2. Rời trang Cài đặt rồi quay lại (hoặc đóng/mở lại app).
3. Bảng model khả dụng của kết nối đó vẫn hiện đúng danh sách đã tải lần trước (không rỗng);
   vẫn chọn lại được model mặc định từ bảng đó.

## Tiêu chí xong (nguyên văn lộ trình)

Tải danh sách model → lưu kết nối → rời trang Cài đặt rồi quay lại (hoặc đóng/mở lại app) →
bảng model khả dụng của kết nối đó vẫn hiện đúng danh sách đã tải lần trước (không rỗng); vẫn
chọn lại được model mặc định từ bảng đó.

## Phạm vi

Chỉ gồm đúng hạng mục này (BE+FE), không mở rộng thêm tính năng model khác.
