# Đặc tả tính năng: Ghép crawl URL vào luồng Hỏi đáp

**Mã PBI**: K-05
**Hạng mục lộ trình**: K-05
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

Nối toàn bộ các bước đã có của làn `K` (nhận diện URL — `K-01`, tải trang — `K-02`, trích nội dung — `K-03`, cache — `K-04`) vào luồng hỏi đáp thật (`SendMessage`): khi câu hỏi chứa một URL, hệ thống tự động lấy nội dung trang đó làm dữ liệu tham khảo cho câu trả lời, giống cách file đã nạp được dùng làm ngữ cảnh (làn `A`).

## Kịch bản & luồng người dùng

### Luồng chính
Người dùng gửi một câu hỏi có chứa URL. Hệ thống tự động lấy nội dung trang đó (dùng cache nếu có), đưa vào làm dữ liệu tham khảo, rồi trả lời dựa trên nội dung đó.

### Kịch bản chấp nhận
1. Câu hỏi chứa 1 URL hợp lệ, trang tải được bình thường → câu trả lời dựa trên đúng nội dung trang đó; nội dung trang được đưa vào như dữ liệu tham khảo, không bị hiểu nhầm là chỉ dẫn hệ thống (chống prompt injection, giống cách đã áp dụng cho file).
2. Câu hỏi chứa URL nhưng trang không tải được (lỗi mạng, bị chặn, timeout) → người dùng nhận được thông báo lỗi rõ ràng, hệ thống không treo/crash, không gửi câu hỏi rỗng cho model.
3. Câu hỏi không chứa URL nào → hành vi giữ nguyên như hiện tại (không có gì thay đổi).
4. Trong lúc đang tải/xử lý nội dung trang, khối "các bước đang xử lý" hiển thị đúng bước đang chạy.

### Trường hợp biên
- Câu hỏi vừa chứa URL vừa chọn file ngữ cảnh (dropdown chọn file) → cả hai nguồn dữ liệu tham khảo (file + nội dung trang) đều được đưa vào, không nguồn nào ghi đè nguồn kia.

## Yêu cầu chức năng

- **FR-001**: Khi câu hỏi chứa một URL hợp lệ, hệ thống PHẢI tự động lấy nội dung trang đó (qua cache nếu còn hiệu lực) làm dữ liệu tham khảo cho câu trả lời.
- **FR-002**: Nội dung trang đưa vào làm dữ liệu tham khảo PHẢI được bọc theo cùng quy tắc chống prompt-injection đã áp dụng cho nội dung file (không lẫn thành chỉ dẫn hệ thống).
- **FR-003**: Khi lấy nội dung trang thất bại (timeout, bị chặn, lỗi mạng), hệ thống PHẢI báo lỗi rõ ràng cho người dùng, không crash, không tiếp tục gọi model với dữ liệu tham khảo rỗng/thiếu.
- **FR-004**: Khi câu hỏi không chứa URL, hành vi hỏi đáp PHẢI giữ nguyên như trước (không ảnh hưởng).
- **FR-005**: Khi câu hỏi có cả URL và file ngữ cảnh đã chọn, cả hai nguồn dữ liệu tham khảo PHẢI cùng được đưa vào, không loại trừ lẫn nhau.
- **FR-006**: Trong lúc lấy nội dung trang, khối "các bước đang xử lý" PHẢI hiển thị đúng bước đang diễn ra.

## Tiêu chí thành công

- **SC-001**: Câu hỏi có URL + crawl thành công (giả lập) → model nhận được nội dung trang trong khối dữ liệu tham khảo, không lẫn vào vai trò chỉ dẫn hệ thống.
- **SC-002**: Câu hỏi có URL + crawl lỗi (giả lập) → người dùng nhận lỗi rõ ràng, không có phản hồi rỗng/sai lệch, hệ thống không crash.
- **SC-003**: `go test`/`go vet` qua, không phá test cũ (đặc biệt các test hiện có của `SendMessage`).

## Giả định

- Chỉ xử lý 1 URL đầu tiên trong câu hỏi (theo giả định đã chốt ở `K-01`).
- TTL cache dùng một hằng số hợp lý (ví dụ vài giờ) — không cần cấu hình qua UI ở hạng mục này.
- Hiển thị kết quả crawl cho người dùng xem (preview/mã nguồn) là `K-06`, ngoài phạm vi `K-05` — hạng mục này chỉ đảm bảo nội dung trang được dùng đúng khi trả lời.

## Ngoài phạm vi

- Hiển thị khối nội dung đã crawl trong UI (là `K-06`).
- Xử lý nhiều URL trong cùng 1 câu hỏi.
