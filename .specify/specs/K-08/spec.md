# Đặc tả tính năng: Báo lỗi rõ ràng khi crawl trang không đủ nội dung (SPA)

**Mã PBI**: K-08
**Hạng mục lộ trình**: K-08
**Ngày tạo**: 2026-12-30
**Trạng thái**: Nháp

## Mô tả tổng quan

Khi URL người dùng dán vào câu hỏi là một trang web render bằng JavaScript (SPA — React/Vue), HTML thô tải về gần như rỗng (chỉ có khung `<div id="root"></div>`) — `ExtractMarkdown` hiện trả về thành công với nội dung gần rỗng, context gần như vô nghĩa vẫn được âm thầm đưa vào prompt gửi LLM. Cần phát hiện trường hợp này và báo lỗi rõ ràng cho người dùng, giống các lỗi crawl khác (đã có ở `K-05`), thay vì để model trả lời mơ hồ dựa trên gần như không có dữ liệu.

## Kịch bản & luồng người dùng

### Luồng chính

Given người dùng dán URL của một trang SPA (nội dung chính render bằng JS, HTML thô gần như rỗng),
When app crawl trang đó,
Then hệ thống nhận ra nội dung trích được quá ngắn và báo lỗi rõ ràng, không gọi LLM với ngữ cảnh gần rỗng.

### Kịch bản chấp nhận

1. Crawl một trang có HTML thô gần rỗng (dạng SPA) → nhận lỗi rõ ràng nêu lý do (trang cần JavaScript để hiển thị nội dung), không coi là crawl thành công.
2. Crawl một trang bài viết bình thường (nội dung tĩnh đủ dài) → vẫn thành công như trước, không bị báo lỗi nhầm.

### Trường hợp biên

- Trang có nội dung ngắn thật (không phải SPA, chỉ đơn giản là bài viết ngắn) có thể bị báo lỗi nhầm nếu ngưỡng đặt quá cao — chấp nhận đánh đổi này, ưu tiên bắt đúng case SPA rõ ràng (gần như rỗng tuyệt đối) hơn là phân biệt chính xác tuyệt đối.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI phát hiện khi nội dung trích được từ một trang quá ngắn so với ngưỡng tối thiểu.
- **FR-002**: Khi phát hiện nội dung quá ngắn, hệ thống PHẢI trả lỗi rõ ràng cho người dùng thay vì tiếp tục coi là crawl thành công.
- **FR-003**: Trang có nội dung bình thường (đủ dài) KHÔNG ĐƯỢC bị ảnh hưởng bởi thay đổi này.

## Tiêu chí thành công

- **SC-001**: 100% trường hợp HTML thô dạng SPA (gần rỗng) trả về lỗi rõ ràng thay vì nội dung gần rỗng được coi là thành công.
- **SC-002**: 100% trang bài viết bình thường vẫn crawl thành công như trước khi thay đổi.

## Giả định

- Ngưỡng ký tự cố định (không cấu hình qua UI) — đủ cho phạm vi hạng mục này, giống các giới hạn kỹ thuật khác đã có ở làn `K` (timeout, kích thước tải về).

## Ngoài phạm vi

- Render JS thật (headless browser) để vẫn lấy được nội dung từ SPA — ngoài phạm vi, xem ghi chú ở mục 7d của `docs/lo-trinh-v2.md`.
- Nâng cấp thuật toán chọn vùng nội dung chính (Readability) — thuộc `K-09`.
