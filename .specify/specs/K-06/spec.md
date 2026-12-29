# Đặc tả tính năng: Hiện khối nội dung đã crawl trong Hỏi đáp

**Mã PBI**: K-06
**Hạng mục lộ trình**: K-06
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

`K-05` đã khiến model trả lời dựa trên nội dung trang web khi câu hỏi chứa URL, nhưng người dùng chưa thấy được nội dung đó thực sự là gì. Cần hiện lại nội dung trang đã lấy (dưới dạng Markdown, có thể xem bản render hoặc mã nguồn) ngay dưới câu trả lời, giống cách khối markdown của file đính kèm đã hiển thị (`V-02`/`V-03`).

## Kịch bản & luồng người dùng

### Luồng chính
Người dùng hỏi một câu có chứa URL. Câu trả lời xuất hiện kèm theo một khối hiển thị nội dung đã lấy từ trang đó, có thể bật tắt giữa xem bản render và xem mã nguồn Markdown thô.

### Kịch bản chấp nhận
1. Câu hỏi có URL, trả lời thành công → bên dưới câu trả lời có khối "Nội dung đã lấy từ `<url>`", mặc định hiện bản render; bấm toggle chuyển sang xem mã nguồn Markdown thô, bấm lại quay về bản render.
2. Câu hỏi không có URL → không có khối này xuất hiện, giao diện giữ nguyên như hiện tại.

### Trường hợp biên
- Nhiều khối nội dung crawl trong cùng một phiên hỏi đáp (hỏi nhiều câu có URL khác nhau) → trạng thái toggle của mỗi khối độc lập với nhau.

## Yêu cầu chức năng

- **FR-001**: Khi câu trả lời có kèm nội dung đã crawl, giao diện PHẢI hiện một khối riêng ghi rõ nội dung lấy từ URL nào.
- **FR-002**: Khối đó PHẢI cho phép chuyển qua lại giữa xem bản render và xem mã nguồn Markdown thô.
- **FR-003**: Khi câu trả lời không có nội dung crawl, giao diện PHẢI không hiện khối này (giữ nguyên hành vi cũ).
- **FR-004**: Trạng thái toggle (render/mã nguồn) của mỗi khối PHẢI độc lập giữa các khối khác nhau trong cùng phiên.

## Tiêu chí thành công

- **SC-001**: Hỏi kèm 1 URL (mock IPC) → khối trả lời hiện đúng nội dung đã crawl, có toggle hoạt động đúng như khối markdown file.
- **SC-002**: `vitest run`/`vue-tsc --noEmit`/`eslint` qua, không phá test cũ.

## Giả định

- Để FE biết và hiển thị đúng nội dung đã crawl, `ChatReply` (hợp đồng IPC đã có từ `R-04`) cần thêm trường tùy chọn mang theo URL/tiêu đề/nội dung đã crawl — đây là phần mở rộng hợp đồng tối thiểu cần thiết của `K-05`'s' output, không phải nghiệp vụ mới; chỉ thêm trường, không đổi trường cũ.
- Tái dùng đúng component đã có (`sora-markdown-preview`, `sora-tabs`) và pattern toggle theo index đã dùng ở `V-03` — không tạo component mới.

## Ngoài phạm vi

- Cho phép tải khối nội dung crawl về file `.md` (khác với khối markdown file vốn đã có nút tải).
