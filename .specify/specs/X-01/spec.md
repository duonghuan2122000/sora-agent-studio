# Đặc tả tính năng: Context-usage thật

**Mã PBI**: X-01
**Hạng mục lộ trình**: X-01
**Ngày tạo**: 2026-12-28
**Trạng thái**: Nháp

## Mô tả tổng quan

Sau mỗi lượt hỏi đáp, người dùng cần thấy số token đã dùng/tổng số token khả dụng của model đang chọn tăng đúng theo thực tế, thay vì số cố định (mock) như hiện tại trên `ContextUsageBadge`.

## Kịch bản & luồng người dùng

### Luồng chính

Given người dùng đang ở phiên hỏi đáp, When gửi một câu hỏi và nhận được câu trả lời, Then badge hiển thị `used/total token` cập nhật tăng lên theo đúng số token của lượt chat đó cộng dồn vào các lượt trước.

### Kịch bản chấp nhận

1. Người dùng gửi câu hỏi đầu tiên trong phiên mới → badge chuyển từ số ban đầu (0) sang số token của câu hỏi + câu trả lời.
2. Người dùng gửi tiếp câu hỏi thứ hai → số `used` tăng thêm đúng bằng số token của lượt mới, không reset về 0.
3. Mở lại một phiên hội thoại cũ đã có nhiều lượt → badge hiển thị đúng tổng token cộng dồn của toàn bộ lịch sử đã lưu.

### Trường hợp biên

- Model không trả về thông tin token sử dụng (`usage`) trong response → hệ thống vẫn ước lượng số token hợp lý thay vì hiển thị 0 hoặc lỗi.
- `total` không xác định được theo model → dùng một giá trị mặc định hợp lý, không chia cho 0 (badge đã xử lý total=0 → 0%).

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI trả về số token `used` (đã dùng, cộng dồn toàn bộ lịch sử hội thoại) và `total` (tổng khả dụng) sau mỗi lượt gửi câu hỏi/nhận câu trả lời.
- **FR-002**: Hệ thống PHẢI ưu tiên dùng số token thật do model trả về (field `usage`) nếu có; nếu không có thì ước lượng dựa trên độ dài nội dung.
- **FR-003**: Giao diện PHẢI hiển thị `used`/`total` thật nhận từ BE thay cho số cố định hiện tại, cập nhật ngay sau mỗi lượt chat.

## Tiêu chí thành công

- **SC-001**: Sau khi chat 3 lượt liên tiếp trong cùng phiên, số `used` hiển thị tăng dần (không giảm, không đứng yên) và khác giá trị mock ban đầu.
- **SC-002**: Badge không bao giờ hiển thị NaN hoặc lỗi khi chưa có lượt chat nào.

## Giả định

- Chưa có cách xác định chính xác kích thước context window theo từng model đang chọn (chưa lưu metadata này ở làn S) → dùng một tổng mặc định cấu hình cứng cho `total`, nâng cấp sau khi có thông tin model thật.
- Ước lượng token khi API không trả `usage`: xấp xỉ 4 ký tự/token (quy ước phổ biến, đủ dùng cho hiển thị gần đúng, không cần tokenizer chính xác).

## Ngoài phạm vi

- Cắt bớt lịch sử theo ngân sách token (thuộc M-10).
- Đếm token chính xác bằng tokenizer riêng theo từng model.
- Lưu/khôi phục cấu hình context window theo từng kết nối/model (làn S).
