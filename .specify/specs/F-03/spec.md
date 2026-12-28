# Đặc tả tính năng: Parser PDF (text layer)

**Mã PBI**: F-03
**Hạng mục lộ trình**: F-03
**Ngày tạo**: 2026-12-28
**Trạng thái**: Nháp

## Mô tả tổng quan

Đọc nội dung văn bản từ file PDF có text layer (không phải PDF scan dạng ảnh), trả về danh sách nội dung theo từng trang, làm nền tảng cho các tính năng đọc/chuyển đổi tài liệu PDF sau này (F-05, D-03).

## Kịch bản & luồng người dùng

### Luồng chính

Given một file PDF hợp lệ có text layer, When hệ thống trích xuất nội dung, Then hệ thống trả về danh sách các trang, mỗi trang gồm số trang và nội dung text của trang đó, theo đúng thứ tự trang trong file.

### Kịch bản chấp nhận

1. PDF 1 trang, có chữ → trả về 1 trang với đúng nội dung text.
2. PDF nhiều trang (ví dụ 3 trang) → trả về đúng số trang, đúng thứ tự, đúng nội dung từng trang.
3. PDF không tồn tại/đường dẫn sai → trả về lỗi rõ ràng, không crash.
4. PDF hỏng/không đọc được (file không phải PDF hợp lệ) → trả về lỗi rõ ràng, không crash.

### Trường hợp biên

- Trang trống (không có text) → vẫn trả về trang đó với nội dung rỗng, không bỏ qua trang.
- PDF scan (toàn ảnh, không có text layer) → nằm ngoài phạm vi, trả về nội dung rỗng hoặc gần rỗng cho trang đó (không coi là lỗi hệ thống), ghi rõ giới hạn này.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI đọc được file PDF có text layer từ đường dẫn cục bộ và trích xuất text theo từng trang.
- **FR-002**: Hệ thống PHẢI giữ đúng thứ tự trang và đánh số trang bắt đầu từ 1.
- **FR-003**: Hệ thống PHẢI trả về lỗi tường minh khi file không tồn tại hoặc không phải PDF hợp lệ, không được panic/crash tiến trình.
- **FR-004**: Hệ thống KHÔNG cần xử lý OCR cho PDF dạng ảnh/scan ở hạng mục này (để dành cho F-04).

## Tiêu chí thành công

- **SC-001**: Trích xuất đúng nội dung text của PDF mẫu nhiều trang (kiểm tra qua unit test), không mất/lẫn nội dung giữa các trang.
- **SC-002**: Xử lý file không tồn tại hoặc PDF hỏng mà không làm crash chương trình.
- **SC-003**: Giới hạn "chưa xử lý PDF scan" được ghi chú rõ ràng trong code và tài liệu đi kèm.

## Giả định

- Chỉ xử lý PDF có text layer (text có thể copy được); PDF scan/ảnh thuần được ghi nhận là giới hạn đã biết, xử lý ở hạng mục riêng (F-04 — spike OCR).
- Đầu vào là đường dẫn file cục bộ trên máy người dùng (đồng bộ với các parser khác cùng lộ trình: F-01, F-02).
- Không yêu cầu giữ định dạng/bố cục phức tạp (bảng, cột báo) ở bước này — chỉ cần text thô theo trang.

## Ngoài phạm vi

- OCR cho PDF scan (thuộc F-04).
- Trích xuất hình ảnh, bảng, bố cục phức tạp trong PDF.
- Giao diện người dùng cho việc nạp PDF (thuộc F-05 và các hạng mục FE liên quan).
