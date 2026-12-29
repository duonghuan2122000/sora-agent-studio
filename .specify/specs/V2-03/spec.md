# Đặc tả tính năng: Hiển thị câu trả lời AI theo từng phần (block)

**Mã PBI**: V2-03
**Hạng mục lộ trình**: V2-03
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

Giao diện khung chat hiển thị câu trả lời của AI theo đúng cấu trúc nhiều phần mà hệ thống đã nhận diện (hạng mục trước, `V2-02`) — mỗi phần là đoạn text thường hoặc file kết quả — thay vì chỉ dựa vào 1 cờ "có file kết quả hay không" như trước. Nhờ đó, một câu trả lời có thể chứa nhiều đoạn text và/hoặc nhiều file kết quả, hiển thị đúng thứ tự, đúng từng phần.

## Kịch bản & luồng người dùng

### Luồng chính

Người dùng hỏi AI, AI trả lời có cả đoạn giới thiệu lẫn 1 (hoặc nhiều) file kết quả → khung chat hiển thị đúng đoạn giới thiệu dạng text, kèm theo đúng số lượng chip file tương ứng, mỗi chip mở đúng nội dung file của nó.

### Kịch bản chấp nhận

1. Câu trả lời có 1 đoạn text + 1 file kết quả → hiển thị đoạn text (dạng markdown) rồi đến 1 chip file, bấm chip mở đúng nội dung file đó (không lẫn đoạn text dẫn).
2. Câu trả lời có nhiều file kết quả trong cùng 1 lượt → mỗi file hiện 1 chip riêng, mở đúng nội dung từng file.
3. Câu trả lời chỉ có text (không có file) → hiển thị như một câu trả lời bình thường, không có chip nào.
4. Mở lại một hội thoại cũ (lưu trước khi có tính năng này) → vẫn hiển thị đúng như trước (text thường hoặc chip file tuỳ nội dung cũ), không có hội thoại nào bị vỡ.

### Trường hợp biên

- Câu trả lời đang hiển thị dần trong lúc AI còn soạn (stream) → hiển thị tạm như đoạn text thường đang chạy dần, không cần đợi xác định đủ các phần mới hiển thị.

## Yêu cầu chức năng

- **FR-001**: Giao diện PHẢI hiển thị câu trả lời của AI theo đúng từng phần đã nhận diện (đoạn text / file kết quả), theo đúng thứ tự.
- **FR-002**: Mỗi phần file kết quả PHẢI hiển thị một chip riêng, bấm vào mở đúng nội dung của riêng phần đó (không lẫn nội dung đoạn text khác trong cùng câu trả lời).
- **FR-003**: Khi câu trả lời chỉ có phần text (không có phần file nào), giao diện PHẢI hiển thị như một câu trả lời bình thường, không có chip nào.
- **FR-004**: Mở lại hội thoại cũ (lưu trước khi có tính năng này, chỉ có nội dung dạng chuỗi đơn) PHẢI vẫn hiển thị đúng, không bị vỡ hay mất nội dung.

## Tiêu chí thành công

- **SC-001**: Một câu trả lời chứa nhiều file kết quả trong cùng 1 lượt hỏi → hiện đủ số chip tương ứng, mỗi chip mở đúng nội dung của file đó (không có file nào bị trộn nội dung với file khác hay với đoạn text dẫn).
- **SC-002**: Toàn bộ hội thoại cũ (trước tính năng này) mở lại không có trường hợp nào hiển thị sai hoặc lỗi.

## Giả định

- Hạng mục này chỉ đổi cách hiển thị; cách AI trả lời và cách hệ thống lưu trữ đã có sẵn từ `V2-01`/`V2-02`, không đổi gì thêm ở đây.
- "File kết quả" vẫn là khái niệm đã có từ `V-06` — tái dùng lại giao diện chip/panel xem nội dung đã có, chỉ đổi nguồn dữ liệu cấp cho nó.

## Ngoài phạm vi

- Đổi cách AI được yêu cầu trả lời hoặc cách lưu trữ (đã xong ở `V2-01`/`V2-02`).
- Di trú dữ liệu hội thoại cũ.
