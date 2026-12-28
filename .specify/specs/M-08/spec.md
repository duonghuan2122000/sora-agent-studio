# Đặc tả tính năng: Hỏi đáp tự do nối LLM thật

**Mã PBI**: M-08
**Hạng mục lộ trình**: M-08
**Ngày tạo**: 2026-12-28
**Trạng thái**: Nháp

## Mô tả tổng quan

Nối màn hình Hỏi đáp (hiện đang hiển thị dữ liệu mock) với model AI thật: người dùng gõ câu hỏi không kèm file, hệ thống gửi tới model đã cấu hình mặc định (làn S), lưu câu hỏi và câu trả lời vào lịch sử hội thoại, hiển thị câu trả lời thật trên giao diện.

## Kịch bản & luồng người dùng

### Luồng chính

1. Người dùng gõ câu hỏi vào ô nhập của màn Hỏi đáp, bấm gửi (hoặc Enter).
2. Câu hỏi hiện ngay trên khung chat (bong bóng "user").
3. Hệ thống gửi câu hỏi tới model đã cấu hình mặc định, hiển thị trạng thái "đang xử lý".
4. Model trả lời → hiển thị bong bóng "assistant" với nội dung trả lời thật.
5. Câu hỏi và câu trả lời được lưu vào lịch sử hội thoại hiện tại (tạo mới phiên nếu đây là câu hỏi đầu tiên).

### Kịch bản chấp nhận

1. Chưa có kết nối mặc định nào được cấu hình → gửi câu hỏi báo lỗi rõ ràng ("Chưa có kết nối model mặc định, vào Cài đặt để thêm"), không crash app, không lưu message rác.
2. Model trả lời lỗi (mạng/API lỗi) → hiển thị lỗi trên khung chat, câu hỏi của người dùng vẫn được lưu lại (không mất), câu trả lời lỗi không bị lưu vào lịch sử.
3. Gửi nhiều câu hỏi liên tiếp trong cùng phiên → model nhận được ngữ cảnh các lượt hỏi/đáp trước đó trong cùng phiên.

### Trường hợp biên

- Câu hỏi rỗng/toàn khoảng trắng → không gửi.
- Phiên hội thoại mới (chưa có id) → tự tạo phiên khi lưu câu hỏi đầu tiên.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI gửi câu hỏi của người dùng kèm lịch sử hội thoại hiện tại tới model của kết nối mặc định và trả về câu trả lời.
- **FR-002**: Hệ thống PHẢI lưu câu hỏi và câu trả lời vào lịch sử hội thoại (bảng đã có từ M-07) sau khi có kết quả.
- **FR-003**: Hệ thống PHẢI báo lỗi rõ ràng cho người dùng khi chưa có kết nối mặc định hoặc khi gọi model thất bại, không làm mất câu hỏi đã gõ.
- **FR-004**: Giao diện Hỏi đáp PHẢI thay toàn bộ danh sách tin nhắn mock bằng dữ liệu thật lấy từ lịch sử hội thoại và kết quả gọi model.

## Tiêu chí thành công

- **SC-001**: Gõ một câu hỏi không kèm file và gửi, trong vòng thời gian chờ hợp lý (phụ thuộc model, không tính giây cụ thể) nhận được câu trả lời thật hiển thị đúng trên khung chat.
- **SC-002**: Đóng và mở lại phiên hội thoại, toàn bộ câu hỏi/trả lời đã gửi vẫn hiển thị đúng thứ tự.
- **SC-003**: Khi chưa cấu hình kết nối mặc định, người dùng nhận được thông báo lỗi dễ hiểu thay vì app treo/crash.

## Giả định

- Dùng đúng 1 kết nối mặc định đã cấu hình ở làn S (S-02/S-08), API tương thích chuẩn OpenAI (`/chat/completions`), tương tự cách làn S đã gọi `/models` ở S-04/S-05.
- Chưa cần event streaming theo từng token — trả lời nguyên khối sau khi model trả về đủ là chấp nhận được cho hạng mục này (có thể nâng cấp streaming ở hạng mục sau nếu cần).
- Chưa xử lý câu hỏi kèm file đính kèm (nằm trong làn A, hạng mục A-05).

## Ngoài phạm vi

- Hỏi đáp có file đính kèm (A-01…A-05).
- Context-usage token thật (X-01).
- Event streaming theo token.
