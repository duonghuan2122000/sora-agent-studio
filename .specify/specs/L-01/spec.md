# Đặc tả tính năng: Log request/response gửi LLM

**Mã PBI**: L-01
**Hạng mục lộ trình**: L-01
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

Mỗi lần ứng dụng gọi LLM để trả lời câu hỏi, toàn bộ nội dung đã gửi đi (messages, model đang dùng) và nội dung nhận về (câu trả lời hoặc lỗi) được ghi lại thành 1 bản ghi trong thư mục log trên máy người dùng, để người vận hành/người phát triển xem lại khi cần debug (model không tuân prompt, lỗi provider...) mà không phải tự thêm log tạm mỗi lần nghi ngờ.

## Kịch bản & luồng người dùng

### Luồng chính

Người dùng hỏi bất kỳ câu hỏi nào trong khung chat → ứng dụng gọi LLM như bình thường, trả lời hiển thị không đổi → đồng thời, một bản ghi log mới (chứa đúng nội dung đã gửi/nhận) xuất hiện trong thư mục log của ứng dụng.

### Kịch bản chấp nhận

1. Hỏi 1 câu bất kỳ, nhận được câu trả lời bình thường → mở thư mục log, thấy 1 bản ghi mới chứa đầy đủ nội dung đã gửi cho LLM (toàn bộ các lượt hội thoại/system prompt đã ghép) và nội dung trả lời.
2. Gọi LLM nhưng bị lỗi (model offline, sai cấu hình...) → bản ghi log vẫn được tạo, chứa nội dung đã gửi đi và thông báo lỗi nhận được (thay vì nội dung trả lời).
3. Hỏi nhiều câu liên tiếp → mỗi lần gọi LLM tạo đúng 1 bản ghi riêng, không ghi đè lên bản ghi trước.

### Trường hợp biên

- Ứng dụng chưa từng ghi log lần nào (lần chạy đầu) → thư mục log tự tạo, không báo lỗi.
- Nội dung gửi/nhận rất dài (nhiều lượt hội thoại, file đính kèm lớn) → vẫn ghi đầy đủ, không cắt bớt.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI ghi lại một bản ghi riêng biệt cho mỗi lần gọi LLM, gồm: toàn bộ nội dung đã gửi đi (mọi lượt hội thoại, system prompt, dữ liệu tham khảo đã ghép vào) và model đang dùng.
- **FR-002**: Hệ thống PHẢI ghi lại nội dung LLM trả về trong cùng bản ghi — nội dung câu trả lời khi thành công, hoặc thông báo lỗi khi gọi LLM thất bại.
- **FR-003**: Các bản ghi PHẢI được lưu trữ liên tục (không ghi đè lẫn nhau), nằm trong thư mục dữ liệu của ứng dụng trên máy người dùng (không phải thư mục tạm, không mất khi tắt ứng dụng).
- **FR-004**: Hệ thống KHÔNG được ghi thêm bất kỳ thông tin bí mật nào (mật khẩu, khoá bí mật khác của ứng dụng) ngoài những gì vốn đã được gửi cho LLM như một phần nội dung request.
- **FR-005**: Việc ghi log PHẢI luôn bật, không yêu cầu người dùng bật/tắt qua màn hình Cài đặt (đơn giản hoá, tránh thêm 1 tuỳ chọn cấu hình chưa cần thiết).

## Tiêu chí thành công

- **SC-001**: Sau khi hỏi bất kỳ câu nào trong khung chat, người vận hành có thể mở thư mục log và thấy 1 bản ghi mới, đọc được đầy đủ nội dung đã gửi/nhận mà không cần công cụ debug mạng riêng.
- **SC-002**: Khi gọi LLM lỗi, bản ghi log vẫn giúp xác định được chính xác nội dung đã gửi đi và lỗi nhận lại, không cần tái hiện lại lỗi bằng cách khác.

## Giả định

- Log phục vụ debug nội bộ trên máy người dùng, không phải nhật ký kiểm toán (audit log) tập trung — không cần gửi lên server, không cần xoay vòng/giới hạn dung lượng tự động trong phạm vi hạng mục này.
- "Bí mật" ở FR-004 chỉ tính các giá trị không nằm trong nội dung gửi cho LLM (ví dụ API key kết nối model) — nội dung người dùng đã nhập/file đã nạp vào prompt vốn đã đi tới LLM nên không cần che khi ghi log.

## Ngoài phạm vi

- Giao diện xem log trong ứng dụng (mở file bằng ứng dụng khác/text editor là đủ cho hạng mục này).
- Xoay vòng log theo thời gian/dung lượng, nén, hay tự xoá log cũ.
- Tuỳ chọn bật/tắt log qua màn hình Cài đặt.
