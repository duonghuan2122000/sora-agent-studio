# Đặc tả tính năng: Tiêu đề khung chat theo đúng hội thoại đang mở

**Mã PBI**: H-02
**Hạng mục lộ trình**: H-02
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

Tiêu đề hiện ở đầu khung chat (Hỏi đáp) đang hard-code cố định ("Tóm tắt báo cáo Q4", sót lại từ prototype), không đổi theo hội thoại đang mở. Đổi sang hiện đúng tiêu đề thật của hội thoại.

## Kịch bản & luồng người dùng

### Luồng chính

Người dùng mở 1 mục trong "Lịch sử hội thoại" → tiêu đề khung chat đổi đúng theo tiêu đề hội thoại đó.

### Kịch bản chấp nhận

1. Mở 1 hội thoại đã có từ "Lịch sử hội thoại" → tiêu đề khung chat hiện đúng tiêu đề hội thoại đó (không còn chữ cứng).
2. Bấm "Phiên hỏi đáp mới" (chưa gửi câu hỏi nào) → tiêu đề khung chat hiện tiêu đề mặc định (hội thoại chưa có tiêu đề thật).
3. Gửi câu hỏi đầu tiên trong phiên mới → sau khi hội thoại được tạo, tiêu đề khung chat đổi đúng theo tiêu đề vừa sinh (không cần tải lại trang).

## Yêu cầu chức năng

- **FR-001**: Khung chat PHẢI hiện đúng tiêu đề của hội thoại đang mở, lấy từ dữ liệu hội thoại thật (không còn chữ cứng cố định).
- **FR-002**: Khi chưa có hội thoại nào được mở (phiên mới, chưa gửi câu hỏi) PHẢI hiện một tiêu đề mặc định hợp lý.

## Tiêu chí thành công

- **SC-001**: Mở bất kỳ hội thoại nào trong lịch sử → tiêu đề khung chat luôn khớp đúng tiêu đề hội thoại đó, không còn trường hợp hiện chữ cố định sai ngữ cảnh.

## Giả định

- Tiêu đề hội thoại lấy từ danh sách "Lịch sử hội thoại" đã tải sẵn (không cần gọi API riêng).

## Ngoài phạm vi

- Cho phép người dùng tự đổi tên tiêu đề hội thoại (không nằm trong yêu cầu này).
