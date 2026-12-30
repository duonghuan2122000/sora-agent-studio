# Đặc tả tính năng: Nâng cấp trích nội dung chính theo thuật toán kiểu Readability

**Mã PBI**: K-09
**Hạng mục lộ trình**: K-09
**Ngày tạo**: 2026-12-30
**Trạng thái**: Nháp

## Mô tả tổng quan

Cách chọn vùng nội dung chính hiện tại (`ExtractMarkdown`, `K-03`) chỉ tìm cứng thẻ đầu tiên khớp `<main>`, rồi `<article>`, rồi fallback `<body>` — nếu trang không có thẻ `main`/`article` rõ ràng (nhiều trang thực tế dùng `<div>` lồng nhau), hoặc thẻ `article` đầu tiên tìm thấy lại là 1 khối quảng cáo/sidebar có vẻ giống bài viết, kết quả trích ra sẽ sai hoặc lẫn rác. Thay bằng thuật toán chấm điểm mật độ nội dung (ưu tiên khối có nhiều đoạn văn dài, phạt khối nhiều link ngắn kiểu điều hướng) để chọn đúng vùng nội dung chính hơn.

## Kịch bản & luồng người dùng

### Luồng chính

Given một trang HTML có nhiều khối giống nội dung (sidebar nhiều link ngắn, nav lặp lại) xen giữa bài viết thật,
When hệ thống trích nội dung chính,
Then hệ thống chọn đúng vùng bài viết thật, không bị đánh lừa bởi sidebar/nav có cấu trúc thẻ giống `article`/`main`.

### Kịch bản chấp nhận

1. HTML có `<article>` là sidebar (nhiều link ngắn) + 1 `<div>` khác chứa bài viết thật (nhiều đoạn văn dài) → hệ thống chọn đúng `<div>` chứa bài viết, không chọn `<article>` sidebar.
2. HTML đơn giản như trước (chỉ có `<main>`/`<article>`/`<body>` chứa đúng nội dung, không có khối gây nhiễu) → vẫn trích đúng như hành vi hiện tại, không bị thay đổi/thoái lui.

### Trường hợp biên

- Trang không có khối nào đủ "nặng" (toàn link ngắn, ví dụ trang danh mục) → chấp nhận kết quả trích ra ít/không có nội dung, xử lý tiếp bởi ngưỡng nội dung quá ngắn đã có (`K-08`).

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI chọn vùng nội dung chính dựa trên mật độ nội dung thật (đoạn văn dài) thay vì chỉ dựa vào tên thẻ đầu tiên khớp.
- **FR-002**: Hành vi trích xuất với các trang đơn giản (không có khối gây nhiễu) PHẢI giữ nguyên như trước khi nâng cấp.

## Tiêu chí thành công

- **SC-001**: Với HTML mẫu có khối gây nhiễu xen giữa bài viết thật, vùng được chọn là bài viết thật, không phải khối gây nhiễu.
- **SC-002**: Toàn bộ test hiện có của `K-03` (trích tiêu đề/nội dung cơ bản) vẫn pass sau khi đổi thuật toán chọn vùng.

## Giả định

- Không cần thuật toán Readability đầy đủ (hàng trăm dòng của Mozilla Readability.js) — chỉ cần 1 heuristic chấm điểm đơn giản (đếm ký tự text trong đoạn văn trừ đi số lượng link ngắn) đủ giải quyết case sidebar/nav giả danh `article`, giữ code nhỏ gọn đúng tinh thần hạng mục "không bắt buộc, nâng cấp nhẹ".

## Ngoài phạm vi

- Render JavaScript (SPA) — đã xử lý ở `K-08` bằng báo lỗi, không giải quyết ở đây.
