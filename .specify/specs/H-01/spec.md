# Đặc tả tính năng: Fix tiêu đề hội thoại vỡ ký tự UTF-8

**Mã PBI**: H-01
**Hạng mục lộ trình**: H-01
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

Tiêu đề hội thoại tự sinh từ câu hỏi đầu tiên đang cắt chuỗi theo byte, làm vỡ ký tự tiếng Việt có dấu (UTF-8 đa-byte) khi câu hỏi dài hơn giới hạn hiển thị, và không trim khoảng trắng/xuống dòng thừa ở đầu/cuối.

## Kịch bản & luồng người dùng

### Luồng chính

Người dùng gửi câu hỏi đầu tiên dài (tiếng Việt có dấu, trên 80 ký tự) để mở hội thoại mới → tiêu đề hội thoại hiện trong "Lịch sử hội thoại" phải là 80 ký tự đầu, hiển thị đúng, không lẫn ký tự lỗi/thay thế ở cuối.

### Kịch bản chấp nhận

1. Câu hỏi tiếng Việt có dấu dài hơn 80 ký tự → tiêu đề cắt đúng 80 ký tự, hiển thị trọn vẹn, không vỡ ở ký tự cuối.
2. Câu hỏi có khoảng trắng/xuống dòng ở đầu hoặc cuối → tiêu đề đã trim sạch, không còn khoảng trắng/xuống dòng thừa.
3. Câu hỏi ngắn hơn 80 ký tự → tiêu đề giữ nguyên như trước (không đổi hành vi).

### Trường hợp biên

- Câu hỏi đúng 80 ký tự → tiêu đề giữ nguyên toàn bộ, không cắt.
- Câu hỏi toàn khoảng trắng/xuống dòng → giữ hành vi hiện có đối với tiêu đề rỗng (không mở rộng phạm vi xử lý thêm).

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI cắt tiêu đề hội thoại tự sinh theo đơn vị ký tự (rune), không theo byte, để không vỡ ký tự UTF-8 đa-byte.
- **FR-002**: Hệ thống PHẢI loại bỏ khoảng trắng/xuống dòng thừa ở đầu và cuối nội dung câu hỏi trước khi dùng làm tiêu đề.
- **FR-003**: Giới hạn độ dài tiêu đề PHẢI giữ nguyên ngưỡng hiện có (80 ký tự).

## Tiêu chí thành công

- **SC-001**: Mọi tiêu đề hội thoại tự sinh từ câu hỏi tiếng Việt có dấu đều hiển thị đúng, không còn ký tự lỗi/thay thế (`�`) ở cuối.
- **SC-002**: Tiêu đề không còn khoảng trắng/xuống dòng thừa ở đầu/cuối trong mọi trường hợp.

## Giả định

- Chỉ sửa đúng đoạn sinh tiêu đề trong `SaveMessage`, không đổi logic lưu message hay luồng `SendMessage` khác.

## Ngoài phạm vi

- Đổi ngưỡng độ dài tiêu đề (vẫn giữ 80 ký tự).
- Sửa tiêu đề cho hội thoại đã tồn tại trước đó (không hồi tố dữ liệu cũ).
