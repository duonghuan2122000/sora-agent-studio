# Đặc tả tính năng: Set User-Agent giống trình duyệt thật cho crawl URL

**Mã PBI**: K-07
**Hạng mục lộ trình**: K-07
**Ngày tạo**: 2026-12-30
**Trạng thái**: Nháp

## Mô tả tổng quan

Khi crawl URL trong câu hỏi (làn `K`), request HTTP hiện không gửi `User-Agent` nào ngoài mặc định của Go (`Go-http-client/1.1`) — nhiều trang web (đã xác nhận với Wikipedia) chặn thẳng request này bằng `403`, khiến tính năng crawl "không hoạt động" dù mọi cơ chế khác (SSRF, cache, ghép prompt) đều đúng. Gửi `User-Agent` giống trình duyệt thật giải quyết phần lớn case này.

## Kịch bản & luồng người dùng

### Luồng chính

Given người dùng dán một URL vào câu hỏi,
When app gửi request tải nội dung trang,
Then request mang header giống trình duyệt thật (`User-Agent`, `Accept`, `Accept-Language`) thay vì bị site nhận diện là bot và chặn.

### Kịch bản chấp nhận

1. Crawl một URL trước đây trả về `403` do chặn theo `User-Agent` mặc định của Go → nay trả về `200` và có nội dung.
2. Request crawl gửi đi có đúng 3 header: `User-Agent` (chuỗi trình duyệt thật), `Accept` (ưu tiên HTML), `Accept-Language`.

### Trường hợp biên

- Site vẫn chặn dù đã đổi `User-Agent` (chặn theo cơ chế khác như Cloudflare challenge, IP) → vẫn trả lỗi như luồng lỗi hiện có (không yêu cầu xử lý thêm ở hạng mục này).

## Yêu cầu chức năng

- **FR-001**: Mọi request crawl PHẢI gửi header `User-Agent` giống trình duyệt thật (không phải mặc định của Go/thư viện HTTP).
- **FR-002**: Request crawl PHẢI kèm `Accept`/`Accept-Language` hợp lý cho trang HTML.

## Tiêu chí thành công

- **SC-001**: Crawl thử ít nhất 1 URL thật trước đây bị chặn theo User-Agent (vd Wikipedia) → thành công, có nội dung.

## Giả định

- Không cần xoay vòng nhiều User-Agent khác nhau hay giả lập fingerprint trình duyệt đầy đủ — 1 chuỗi UA cố định giống Chrome bản mới là đủ cho phạm vi hạng mục này.

## Ngoài phạm vi

- Xử lý site chặn bằng Cloudflare challenge/JS challenge, rate limit theo IP — không giải quyết được chỉ bằng đổi header.
- Ngưỡng nội dung quá ngắn (SPA) — thuộc `K-08`.
