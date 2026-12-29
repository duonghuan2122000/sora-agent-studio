# Đặc tả tính năng: Chỉ báo file kết quả từ BE thay heuristic đoán ý định ở FE

**Mã PBI**: V-06
**Hạng mục lộ trình**: V-06
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

`V-05` hiện quyết định hiện "file chip" (nội dung markdown gọn trong bong bóng chat) bằng cách đoán ý định từ câu hỏi người dùng ở FE (có chứa từ `.md`/`markdown` hay không) — dễ sai khi người dùng diễn đạt khác đi mà không dùng đúng từ khoá, hoặc khi câu hỏi tình cờ chứa từ khoá nhưng không thật sự yêu cầu xuất file. Tính năng này chuyển việc quyết định sang phía có nhiều ngữ cảnh hơn: chính AI (LLM) tự báo hiệu khi nó **cố ý tạo ra nội dung dạng file** để người dùng tải về, qua một chỉ báo tường minh ở cuối câu trả lời; BE nhận diện chỉ báo đó và gắn vào kết quả trả về cho FE.

## Kịch bản & luồng người dùng

### Luồng chính

Người dùng hỏi theo cách diễn đạt bất kỳ nhưng rõ ý muốn có một file kết quả (không nhất thiết phải gõ đúng chữ ".md" hay "markdown") → AI trả lời đúng nội dung được yêu cầu, kết thúc bằng 1 chỉ báo mà người dùng không nhìn thấy → BE nhận diện chỉ báo, tách khỏi nội dung hiển thị, báo cho FE biết đây là một file kết quả (kèm tên file) → FE hiện file chip + panel xem nội dung (theo `V-05`), không cần tự đoán.

### Kịch bản chấp nhận

1. Hỏi theo cách diễn đạt khác (không chứa từ "markdown"/".md") nhưng rõ ý muốn xuất file (ví dụ "viết giúp tôi một bản báo cáo để tôi lưu lại") và AI xác nhận tạo nội dung dạng file → vẫn hiện đúng file chip, không phụ thuộc từ khoá trong câu hỏi.
2. Hỏi một câu thường (không yêu cầu xuất file) nhưng câu trả lời của AI tình cờ có định dạng markdown (in đậm, danh sách) → AI không thêm chỉ báo → không hiện file chip, nội dung hiện bình thường trong bong bóng.
3. Hỏi xem nội dung file đã upload dưới dạng markdown (luồng D-05/V-02, không qua AI tự sinh) → không bị ảnh hưởng, vẫn hoạt động như cũ.
4. Chỉ báo không bao giờ hiện ra cho người dùng thấy trong nội dung câu trả lời (không lẫn vào bong bóng chat hay nội dung tải về).

### Trường hợp biên

- AI quên không thêm chỉ báo dù người dùng có yêu cầu xuất file → hệ thống coi như câu trả lời thường (không có file chip) — chấp nhận được, không có cơ chế dự phòng nào khác ở giai đoạn này.
- AI thêm chỉ báo nhưng định dạng sai (ví dụ thiếu tên file) → BE không nhận diện được, coi như không có chỉ báo, câu trả lời hiện bình thường.
- Cuộc hội thoại cũ đã lưu trước khi có tính năng này (không có chỉ báo trong dữ liệu đã lưu) → hiện bình thường như trước, không có file chip (không cần xử lý hồi tố).

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI luôn kèm theo hướng dẫn cho AI về cách phát tín hiệu "đây là file kết quả" trong mọi lượt chat, không phụ thuộc vào việc người dùng có tự tuỳ chỉnh "system prompt" (`S-06`) hay không.
- **FR-002**: Khi câu trả lời của AI chứa đúng chỉ báo đã quy định, hệ thống PHẢI tách chỉ báo ra khỏi nội dung trước khi lưu/hiển thị, và báo cho FE biết tên file kèm theo.
- **FR-003**: Khi câu trả lời không chứa chỉ báo (hoặc chỉ báo sai định dạng), hệ thống PHẢI coi như câu trả lời thường — không ảnh hưởng tới nội dung hiển thị.
- **FR-004**: FE PHẢI dùng đúng tín hiệu từ BE để quyết định hiện file chip (theo `V-05`), không còn dựa vào từ khoá trong câu hỏi của người dùng.
- **FR-005**: Chỉ báo PHẢI không bao giờ xuất hiện trong nội dung người dùng nhìn thấy (bong bóng chat, panel xem nội dung, file tải về).

## Tiêu chí thành công

- **SC-001**: Hỏi AI tạo nội dung file bằng nhiều cách diễn đạt khác nhau (không nhất thiết chứa từ "markdown"/".md") → hiện đúng file chip ở các trường hợp AI xác nhận tạo file.
- **SC-002**: Câu trả lời thường có cú pháp markdown nhưng không phải file kết quả → không hiện file chip (giảm hẳn tỷ lệ "hiện nhầm" so với cách đoán theo từ khoá cũ).
- **SC-003**: 100% nội dung hiển thị cho người dùng (chat, panel, file tải về) không còn dấu vết của chỉ báo.

## Giả định

- Chỉ báo dùng định dạng cố định dạng comment HTML ở cuối câu trả lời (không hiện khi render markdown vì trình duyệt/renderer markdown bỏ qua comment HTML), BE nhận diện bằng regex đơn giản — không cần ép AI trả JSON đầy đủ structured output (phức tạp hơn, rủi ro AI trả sai cấu trúc cao hơn với một dòng chỉ báo ngắn).
- Áp dụng cho nhánh AI tự sinh nội dung (không qua file đã convert) — nhánh `markdownFile` (D-05, đã có fileID thật) và `crawledPage` (K-06) không thay đổi.
- Không có cơ chế thử lại hay sửa lỗi tự động khi AI quên thêm chỉ báo — chấp nhận tỷ lệ bỏ sót nhất định, giống rủi ro vốn có khi dựa vào LLM làm theo hướng dẫn.

## Ngoài phạm vi

- Không đổi cách hiển thị file chip/panel đã có từ `V-05`.
- Không đổi luồng `markdownFile` (D-05) hay `crawledPage` (K-06).
- Không thêm cơ chế nhắc lại/sửa khi AI quên thêm chỉ báo.
