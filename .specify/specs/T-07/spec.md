# Đặc tả tính năng: Tuỳ chọn bật/tắt thông báo khi có câu trả lời mới

**Mã PBI**: T-07
**Hạng mục lộ trình**: T-07
**Ngày tạo**: 2026-12-30
**Trạng thái**: Nháp

## Mô tả tổng quan

Người dùng có thể bật/tắt việc gửi thông báo hệ điều hành khi có câu trả lời mới (`T-05`) trong màn Cài đặt. Khi tắt, hệ thống không gửi thông báo nào nữa, kể cả khi cửa sổ đang ẩn.

## Kịch bản & luồng người dùng

### Luồng chính

Given người dùng đang ở màn Cài đặt,
When người dùng tắt tuỳ chọn "Thông báo khi có câu trả lời mới",
Then từ lúc đó, hệ thống không gửi thông báo hệ điều hành nữa, kể cả khi điều kiện gửi (cửa sổ ẩn, trả lời xong) vẫn xảy ra.

### Kịch bản chấp nhận

1. Bật/tắt tuỳ chọn → giá trị được lưu lại, còn nguyên sau khi mở lại app.
2. Tắt tuỳ chọn, sau đó cửa sổ ẩn + trả lời hoàn tất → không có thông báo nào được gửi.
3. Bật lại tuỳ chọn, cửa sổ ẩn + trả lời hoàn tất → thông báo được gửi lại bình thường.

### Trường hợp biên

- Chưa từng cấu hình (lần đầu mở app) → mặc định BẬT (giữ hành vi hiện tại của `T-05`, không cần người dùng tự bật).

## Yêu cầu chức năng

- **FR-001**: Màn Cài đặt PHẢI có tuỳ chọn bật/tắt "Thông báo khi có câu trả lời mới", lưu lại được.
- **FR-002**: Khi tuỳ chọn đang tắt, hệ thống KHÔNG ĐƯỢC gửi thông báo hệ điều hành dù mọi điều kiện khác (cửa sổ ẩn, trả lời xong) đều đúng.
- **FR-003**: Mặc định (chưa cấu hình) PHẢI là bật.

## Tiêu chí thành công

- **SC-001**: 100% lần bật/tắt tuỳ chọn lưu đúng giá trị, còn nguyên qua lần mở app tiếp theo.
- **SC-002**: 100% lần tuỳ chọn đang tắt, không có thông báo hệ điều hành nào được gửi dù điều kiện gửi xảy ra.

## Giả định

- Lưu qua cơ chế cài đặt chung đã có (key/value trong bảng `app_settings`, giống `system_prompt` ở `S-06`) — không cần bảng/cơ chế lưu riêng.
- Toggle tự lưu ngay khi bấm (không cần nút "Lưu thay đổi" riêng) — nhất quán với kỳ vọng một tuỳ chọn bật/tắt đơn giản có hiệu lực ngay.

## Ngoài phạm vi

- Logic gửi thông báo thật và điều kiện cửa sổ ẩn — đã có ở `T-04`/`T-05`, không đổi lại ở đây.
