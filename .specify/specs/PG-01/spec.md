# Đặc tả tính năng: Phân trang lịch sử hội thoại (BE)

**Mã PBI**: PG-01
**Hạng mục lộ trình**: PG-01
**Ngày tạo**: 2026-12-30
**Trạng thái**: Nháp

## Mô tả tổng quan

Khi mở lại một hội thoại đã lưu, hệ thống hiện tại tải toàn bộ tin nhắn cùng lúc — với hội thoại dài sẽ chậm. Đổi API lấy chi tiết hội thoại sang luôn trả về theo trang (mặc định 20 tin nhắn gần nhất), kèm cờ cho biết còn tin nhắn cũ hơn hay không, để màn hình Hỏi đáp có thể tải thêm dần khi người dùng cuộn lên (sẽ làm ở `PG-02`).

## Kịch bản & luồng người dùng

### Luồng chính

Given một hội thoại đã lưu có nhiều hơn 20 tin nhắn,
When hệ thống lấy chi tiết hội thoại đó lần đầu (không chỉ định tin nhắn bắt đầu),
Then hệ thống trả về đúng 20 tin nhắn gần nhất (theo thứ tự thời gian tăng dần như hiện tại) và một cờ báo còn tin nhắn cũ hơn.

### Kịch bản chấp nhận

1. Hội thoại có trên 20 tin nhắn → lấy chi tiết lần đầu → trả về đúng 20 tin nhắn gần nhất, cờ "còn tin nhắn cũ hơn" = có.
2. Lấy tiếp, chỉ định tin nhắn cũ nhất đã có làm mốc → trả về tối đa 20 tin nhắn cũ hơn kế tiếp, đúng thứ tự thời gian tăng dần.
3. Hội thoại có từ 20 tin nhắn trở xuống → lấy chi tiết trả về đủ toàn bộ, cờ "còn tin nhắn cũ hơn" = không.
4. Lấy tiếp sau khi đã hết tin nhắn cũ hơn → trả về danh sách rỗng, cờ vẫn là không.

### Trường hợp biên

- Hội thoại không tồn tại → báo lỗi như hành vi hiện có, không đổi.
- Hội thoại không có tin nhắn nào → trả về danh sách rỗng, cờ "còn tin nhắn cũ hơn" = không.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI cho phép lấy một trang tin nhắn gần nhất của một hội thoại, mặc định 20 tin nhắn khi không chỉ định số lượng.
- **FR-002**: Hệ thống PHẢI cho phép lấy tiếp trang tin nhắn cũ hơn, tính từ một tin nhắn mốc do người gọi chỉ định.
- **FR-003**: Hệ thống PHẢI báo cho người gọi biết còn tin nhắn cũ hơn trang vừa trả về hay không.
- **FR-004**: Hệ thống PHẢI giữ nguyên thứ tự thời gian tăng dần của tin nhắn trong mỗi trang trả về (tin cũ trước, tin mới sau), kể cả khi lấy trang tin nhắn cũ hơn.
- **FR-005**: Hệ thống KHÔNG được thay đổi hành vi hiện có của luồng xây dựng ngữ cảnh gửi cho model khi trả lời (vẫn dùng toàn bộ lịch sử hội thoại, không giới hạn theo trang) — giới hạn phân trang chỉ áp dụng cho API lấy chi tiết hội thoại dùng để hiển thị.

## Tiêu chí thành công

- **SC-001**: Hội thoại có trên 20 tin nhắn → lấy chi tiết lần đầu chỉ trả về đúng 20 tin nhắn gần nhất kèm cờ "còn tin nhắn cũ hơn" = có.
- **SC-002**: Lấy tiếp với tin nhắn mốc là tin nhắn cũ nhất đã có → trả về tối đa 20 tin nhắn cũ hơn kế tiếp, đúng thứ tự.
- **SC-003**: Hội thoại từ 20 tin nhắn trở xuống → trả về đủ toàn bộ, cờ "còn tin nhắn cũ hơn" = không.
- **SC-004**: Bộ test tự động (`go test`) qua.

## Giả định

- "20 tin nhắn gần nhất" tính theo thứ tự tạo (id tăng dần ~ thời gian tăng dần), không đổi quy ước hiện có.
- Luồng xây dựng ngữ cảnh gửi model (bên trong `SendMessage`) tiếp tục dùng toàn bộ lịch sử, không bị giới hạn 20 tin nhắn — đây là quyết định kỹ thuật để tránh hồi quy chất lượng trả lời của agent, không phải yêu cầu của người dùng cuối nên không cần hỏi làm rõ.

## Ngoài phạm vi

- Giao diện tải thêm khi cuộn lên, loading state — thuộc `PG-02`.
- Đổi cách hiển thị tin nhắn ở FE ngoài việc gọi đúng tham số phân trang tối thiểu để không vỡ build/test.
