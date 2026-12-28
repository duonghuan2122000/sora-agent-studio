# Đặc tả tính năng: Streaming câu trả lời AI

**Mã PBI**: R-04
**Hạng mục lộ trình**: R-04
**Ngày tạo**: 2026-12-28
**Trạng thái**: Nháp

## Mô tả tổng quan

Khi người dùng gửi một câu hỏi trong phiên hỏi đáp, câu trả lời của AI hiện dần ra màn hình theo từng đoạn ngay khi model sinh ra, thay vì người dùng phải đợi toàn bộ câu trả lời xong rồi mới thấy xuất hiện một lần. Sau khi quá trình sinh kết thúc, hành vi lưu lịch sử hội thoại và hiển thị số token đã dùng (context-usage) vẫn đúng như luồng không-stream hiện tại.

## Kịch bản & luồng người dùng

### Luồng chính

1. Người dùng gõ câu hỏi và gửi.
2. Model bắt đầu sinh câu trả lời; nội dung xuất hiện dần trong bong bóng chat của AI theo từng đoạn nhỏ, liên tục cho tới khi hoàn tất — không phải chờ rồi hiện trọn vẹn.
3. Khi model sinh xong, bong bóng chat giữ nguyên toàn bộ nội dung đã hiện dần (không bị thay thế/nhấp nháy lại).
4. Lịch sử hội thoại (câu hỏi + câu trả lời đầy đủ) được lưu vào DB giống hệt luồng không-stream hiện tại.
5. Số liệu context-usage (token đã dùng/tổng) cập nhật đúng như luồng không-stream hiện tại.

### Kịch bản chấp nhận

1. Hỏi 1 câu bình thường → câu trả lời xuất hiện dần theo nhiều đoạn trong lúc chờ, không phải xuất hiện một lần sau khi xong.
2. Sau khi trả lời xong, mở lại lịch sử hội thoại (đóng/mở lại phiên) → câu trả lời đã lưu đầy đủ, đúng nội dung đã hiển thị.
3. Sau khi trả lời xong, context-usage hiển thị đúng số token đã cộng dồn, giống như khi tắt streaming.
4. Người dùng bấm gửi lại (retry) sau khi một lượt stream lỗi giữa chừng → luồng xử lý lỗi hiện có (phân loại lỗi, nút retry) vẫn hoạt động bình thường.

### Trường hợp biên

- Kết nối tới model bị ngắt giữa chừng khi đang stream → hiển thị lỗi theo đúng cơ chế phân loại lỗi hiện có, không để bong bóng chat treo dở dang vô thời hạn.
- Model trả lời rất ngắn (ít hơn 1 đoạn) → vẫn hoạt động đúng, không bắt buộc phải có nhiều hơn 1 đoạn.
- Người dùng gửi câu hỏi mới trong khi câu trả lời trước vẫn đang stream dở → ngoài phạm vi hạng mục này (xem Ngoài phạm vi); hành vi giữ nguyên như hiện tại (không đổi: chặn/disable gửi mới trong lúc đang có 1 lượt chờ trả lời, như luồng không-stream hiện tại).

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI hiển thị nội dung câu trả lời của AI dần theo từng đoạn ngay khi có dữ liệu mới từ model, trong suốt thời gian model đang sinh câu trả lời.
- **FR-002**: Hệ thống PHẢI giữ nguyên đầy đủ nội dung đã hiển thị dần sau khi quá trình sinh hoàn tất, không hiển thị lại/ghi đè gây nhấp nháy.
- **FR-003**: Hệ thống PHẢI lưu lịch sử hội thoại (câu hỏi, câu trả lời đầy đủ) vào cơ sở dữ liệu cục bộ sau khi stream kết thúc, với nội dung và hành vi tương đương luồng không-stream hiện tại.
- **FR-004**: Hệ thống PHẢI cập nhật số liệu context-usage (token đã dùng) sau khi stream kết thúc, với giá trị tương đương luồng không-stream hiện tại.
- **FR-005**: Khi quá trình stream gặp lỗi (mất kết nối, lỗi từ model...), hệ thống PHẢI báo lỗi cho người dùng theo đúng cơ chế phân loại lỗi và cho phép thử lại (retry) đã có sẵn trong luồng không-stream hiện tại.

## Tiêu chí thành công

- **SC-001**: Khi hỏi 1 câu, người dùng thấy câu trả lời xuất hiện thành nhiều đoạn nối tiếp nhau trong lúc đang chờ, thay vì đợi rồi hiện trọn vẹn một lần.
- **SC-002**: Sau khi một câu trả lời stream xong, mở lại lịch sử hội thoại cho đúng nội dung đã hiển thị — không mất/sai dữ liệu so với luồng không-stream hiện tại.
- **SC-003**: Sau khi một câu trả lời stream xong, số liệu context-usage hiển thị đúng như luồng không-stream hiện tại (không chênh lệch).
- **SC-004**: Khi stream lỗi giữa chừng, người dùng vẫn thấy được thông báo lỗi và có thể thử lại, không bị treo giao diện.

## Giả định

- Model/kết nối đang dùng hỗ trợ chế độ streaming theo chuẩn tương thích OpenAI (Server-Sent Events, `stream: true`); nếu một kết nối cụ thể không hỗ trợ, coi là ngoài phạm vi xử lý đặc biệt ở hạng mục này (vẫn hoạt động, chỉ là trả lời xuất hiện trong 1 đoạn như trước).
- Hành vi giới hạn lịch sử theo ngân sách token (M-10) và chèn system prompt (M-09) giữ nguyên, không đổi do hạng mục này.
- Chỉ áp dụng cho luồng hỏi đáp tự do hiện có (M-08); hành vi hỏi đáp theo file (A-05, RAG) có thể chưa cần streaming ngay, có thể bổ sung ở hạng mục khác nếu cần.

## Ngoài phạm vi

- Cho phép hủy (cancel) một lượt đang stream giữa chừng.
- Cho phép gửi câu hỏi mới trong khi câu trả lời trước còn đang stream (vẫn giữ hành vi chặn hiện tại).
- Streaming cho luồng hỏi đáp theo file đính kèm (A-05).
