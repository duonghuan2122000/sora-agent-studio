# Đặc tả tính năng: Trích nội dung chính từ HTML sang Markdown

**Mã PBI**: K-03
**Hạng mục lộ trình**: K-03
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

Sau khi `K-02` tải được HTML thô của một trang web, cần trích ra phần nội dung thật sự hữu ích (tiêu đề + nội dung chính), bỏ các phần rác (menu điều hướng, script, style, footer, quảng cáo), rồi chuyển thành Markdown cơ bản để dùng làm dữ liệu tham khảo cho câu trả lời (ở `K-05`) và hiển thị cho người dùng (ở `K-06`).

## Kịch bản & luồng người dùng

### Luồng chính
Hệ thống nhận HTML thô của một trang (từ `K-02`). Hệ thống trả về: tiêu đề trang + nội dung chính dưới dạng Markdown (heading, đoạn văn, danh sách cơ bản), đã loại bỏ toàn bộ mã HTML/script/style và các phần không phải nội dung chính (nav, footer, quảng cáo).

### Kịch bản chấp nhận
1. HTML có cấu trúc rõ ràng (thẻ `<title>`, `<nav>`, `<main>`/`<article>`, `<footer>`, vài đoạn `<p>`/`<h1>`-`<h3>`/`<ul>`) → output Markdown chỉ còn tiêu đề + nội dung các thẻ chính, không còn nội dung của `<nav>`/`<footer>`.
2. HTML có thẻ `<script>`/`<style>` chứa mã JS/CSS → nội dung bên trong các thẻ này không xuất hiện trong output.
3. HTML không có cấu trúc rõ ràng (không có `<main>`/`<article>`, chỉ có `<body>` với vài `<p>`) → vẫn trích được nội dung văn bản hợp lý, không trả về rỗng một cách vô lý.

### Trường hợp biên
- HTML không có `<title>` → tiêu đề trả về rỗng, không lỗi.
- HTML rỗng hoặc không parse được → trả lỗi rõ ràng, không crash.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI trích được tiêu đề trang (nội dung thẻ `<title>`), rỗng nếu không có.
- **FR-002**: Hệ thống PHẢI loại bỏ hoàn toàn nội dung bên trong thẻ `<script>` và `<style>` khỏi kết quả.
- **FR-003**: Hệ thống PHẢI loại bỏ nội dung thuộc thẻ `<nav>` và `<footer>` khỏi kết quả (các phần điều hướng/chân trang không phải nội dung chính).
- **FR-004**: Hệ thống PHẢI chuyển các thẻ heading (`<h1>`-`<h6>`), đoạn văn (`<p>`), danh sách (`<ul>`/`<ol>`/`<li>`) còn lại thành cú pháp Markdown tương ứng cơ bản.
- **FR-005**: Kết quả trả về PHẢI không còn chứa thẻ HTML thô (dấu `<`/`>` của thẻ).
- **FR-006**: Khi HTML không parse được, hệ thống PHẢI trả lỗi rõ ràng, không panic/crash.

## Tiêu chí thành công

- **SC-001**: Với HTML mẫu có nav/footer/script rác, output Markdown chỉ còn tiêu đề + nội dung chính, không còn thẻ HTML, không còn nội dung nav/footer/script.
- **SC-002**: `go test`/`go vet` qua, không phá test cũ.

## Giả định

- "Nội dung chính" ở mức cơ bản: loại bỏ `script`/`style`/`nav`/`footer`, giữ lại phần còn lại của `<body>` (không cần thuật toán readability phức tạp để tự động phát hiện vùng nội dung chính kiểu Mozilla Readability — nếu trang có `<main>`/`<article>`, ưu tiên nội dung trong đó; nếu không có, dùng toàn bộ `<body>` sau khi đã loại bỏ các thẻ rác).
- Markdown sinh ra ở mức cơ bản (heading/đoạn/list), không cần xử lý bảng/link/ảnh ở hạng mục này — bảng/link phức tạp hơn có thể bổ sung sau nếu cần, không thuộc phạm vi bắt buộc của `K-03`.
- Dùng `golang.org/x/net/html` (đã có sẵn trong `go.mod` dạng indirect dependency, chỉ cần import trực tiếp) để parse — không thêm dependency mới.

## Ngoài phạm vi

- Convert bảng HTML (`<table>`) sang Markdown.
- Giữ lại link (`<a href>`) dạng Markdown link — chỉ lấy text.
- Thuật toán phát hiện nội dung chính kiểu Readability/Mercury (heuristic điểm theo mật độ text).
