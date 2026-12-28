# Đặc tả tính năng: State lỗi thật cho câu hỏi trong màn Hỏi đáp

**Mã PBI**: X-02
**Hạng mục lộ trình**: X-02
**Ngày tạo**: 2026-12-28
**Trạng thái**: Nháp

## Mô tả tổng quan

Khi gửi câu hỏi thất bại (mất mạng, hoặc lỗi khác từ server/model), màn Hỏi đáp phải hiện đúng loại thẻ lỗi (mạng hay không xác định) thay vì dòng chữ lỗi trần, và nút "Thử lại" trên thẻ đó phải gửi lại đúng câu hỏi vừa thất bại.

## Kịch bản & luồng người dùng

### Luồng chính

1. Người dùng gửi câu hỏi (có hoặc không chọn file làm ngữ cảnh).
2. Yêu cầu thất bại do mất kết nối mạng tới server model → hiện thẻ lỗi mạng.
3. Yêu cầu thất bại do nguyên nhân khác (server trả lỗi, convert file lỗi...) → hiện thẻ lỗi không xác định.
4. Người dùng bấm "Thử lại" trên thẻ lỗi → gửi lại đúng câu hỏi (và file ngữ cảnh nếu có) vừa thất bại, không tạo thêm bong bóng câu hỏi mới.
5. Gửi lại thành công → thẻ lỗi biến mất, câu trả lời hiện bình thường.

### Kịch bản chấp nhận

1. Giả lập mất mạng (đổi Base URL của kết nối mặc định sang địa chỉ không kết nối được) rồi hỏi → hiện đúng thẻ lỗi mạng.
2. Giả lập server trả lỗi khác (ví dụ HTTP 500) rồi hỏi → hiện đúng thẻ lỗi không xác định.
3. Bấm "Thử lại" trên thẻ lỗi → gửi lại đúng nội dung câu hỏi trước đó (và đúng file ngữ cảnh đã chọn, nếu có); không hiện thêm bong bóng câu hỏi trùng lặp trong khung chat.
4. Thử lại thành công → thẻ lỗi biến mất, câu trả lời hiện bình thường trong khung chat.
5. Thử lại vẫn thất bại → thẻ lỗi hiện lại (đúng loại theo lỗi mới), vẫn bấm "Thử lại" được tiếp.

### Trường hợp biên

- Câu hỏi có chọn file ngữ cảnh nhưng convert file lỗi (ví dụ file hỏng) → vẫn hiện đúng thẻ lỗi (không xác định, vì không phải lỗi mạng), "Thử lại" vẫn gửi lại kèm đúng fileID đã chọn.
- Gửi câu hỏi mới trong khi thẻ lỗi của câu hỏi trước còn hiện → thẻ lỗi cũ biến mất ngay, không chồng 2 thẻ lỗi.

## Yêu cầu chức năng

- **FR-001**: Khi gửi câu hỏi thất bại vì không kết nối được tới server (mất mạng, hết thời gian chờ), hệ thống PHẢI hiện thẻ lỗi loại "mạng".
- **FR-002**: Khi gửi câu hỏi thất bại vì nguyên nhân khác (không phải lỗi mạng), hệ thống PHẢI hiện thẻ lỗi loại "không xác định".
- **FR-003**: Nút "Thử lại" trên thẻ lỗi PHẢI gửi lại đúng nội dung câu hỏi (và file ngữ cảnh nếu có) đã thất bại trước đó, không tạo thêm bong bóng câu hỏi mới trong khung chat.
- **FR-004**: Gửi lại thành công PHẢI xoá thẻ lỗi và hiện câu trả lời như luồng hỏi đáp bình thường.
- **FR-005**: Chỉ hiện tối đa 1 thẻ lỗi tại một thời điểm — gửi câu hỏi mới hoặc thử lại PHẢI xoá thẻ lỗi cũ trước khi có kết quả mới.

## Tiêu chí thành công

- **SC-001**: Giả lập mất mạng khi hỏi → thẻ lỗi hiện đúng loại "mạng", không phải dòng chữ lỗi trần như trước.
- **SC-002**: Giả lập lỗi khác (API trả 500) khi hỏi → thẻ lỗi hiện đúng loại "không xác định".
- **SC-003**: Bấm "Thử lại" → đúng câu hỏi trước đó được gửi lại, không có bong bóng câu hỏi trùng lặp.
- **SC-004**: Thử lại thành công → thẻ lỗi biến mất, câu trả lời hiện ra bình thường.

## Giả định

- Thẻ lỗi dùng component `SoraChatErrorCard` đã có từ M-05 (`app/ui/src/components/sora-chat-error-card/`), chưa được nối vào màn Hỏi đáp thật — X-02 chỉ nối, không tạo component mới.
- Phân loại "mạng" hay "không xác định" dựa trên nội dung thông báo lỗi BE trả về (đã có sẵn các chuỗi phân biệt được như "hết thời gian chờ", "không kết nối được" cho lỗi mạng).
- Phạm vi chỉ áp dụng cho luồng gửi câu hỏi (`SendMessage`, bao gồm cả lỗi convert file khi câu hỏi có chọn file ngữ cảnh, vì lỗi đó cũng nổi lên qua cùng promise). Lỗi khi tải file lên (khác, đã có cơ chế báo lỗi riêng qua trạng thái file trong sidebar) không thuộc phạm vi này.

## Ngoài phạm vi

- Thẻ lỗi cho luồng tải file lên (UploadFile) — đã có cơ chế hiện trạng thái lỗi riêng trên chip file.
- Nút "Xem chi tiết lỗi" trên thẻ lỗi loại "không xác định" mở ra nội dung gì cụ thể (chỉ cần emit sự kiện đã có sẵn của component, không cần thiết kế thêm hành vi chi tiết).
