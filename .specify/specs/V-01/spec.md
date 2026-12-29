# Đặc tả tính năng: Component render Markdown dùng chung

**Mã PBI**: V-01
**Hạng mục lộ trình**: V-01
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

`R-08` đã có hàm `renderMarkdown()` (marked + DOMPurify) dùng trực tiếp trong `HoiDapView.vue` cho câu trả lời AI. Cần tách thành một component dùng chung `sora-markdown-preview`, nhận nội dung markdown qua prop và tự render + sanitize, để các nơi khác (ví dụ `V-02` — xem file đã convert sang `.md`) tái dùng mà không lặp lại logic.

## Kịch bản & luồng người dùng

### Luồng chính
Một nơi trong UI cần hiển thị nội dung markdown (heading, bold, danh sách, bảng...) dưới dạng đã render thành HTML, thay vì hiện text thô kèm ký tự `#`/`**`/`|`.

### Kịch bản chấp nhận
1. Nội dung có heading/in đậm/danh sách/bảng → render đúng thẻ HTML tương ứng (`<h1>`-`<h6>`, `<strong>`, `<ul>`/`<ol>`, `<table>`).
2. Nội dung chứa `<script>` hoặc thuộc tính `onerror=`/`onclick=` (giả lập nội dung độc hại từ file người dùng tải lên) → bị loại bỏ sau khi sanitize, không còn khả năng thực thi.
3. Nội dung rỗng → không lỗi, render ra rỗng.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI cung cấp một component dùng chung nhận nội dung markdown dạng text và hiển thị dưới dạng HTML đã render.
- **FR-002**: Component PHẢI hỗ trợ cú pháp GFM (bảng, heading, in đậm/nghiêng, danh sách, code block).
- **FR-003**: Component PHẢI sanitize HTML trước khi hiển thị — loại bỏ hoàn toàn mã có thể thực thi (script, event handler HTML) trong mọi trường hợp, kể cả khi nguồn markdown đến từ nội dung không đáng tin cậy (file người dùng tải lên).
- **FR-004**: Component PHẢI dùng lại biến màu/typography sẵn có của dự án (SCSS theo BEM, tiền tố `sora-*`), không thêm thư viện UI/CSS ngoài.

## Tiêu chí thành công

- **SC-001**: Unit test xác nhận heading/in đậm/danh sách/bảng render đúng thẻ HTML tương ứng.
- **SC-002**: Unit test xác nhận nội dung độc hại (`<script>`, `onerror=`) bị loại bỏ sau sanitize.
- **SC-003**: `vitest run` qua, không phá test cũ.

## Giả định

- Component chỉ nhận prop `source: string` (nội dung markdown thô), tự render + sanitize nội bộ — không nhận HTML đã render sẵn từ bên ngoài.
- Dùng lại đúng cặp `marked`+`dompurify` đã có trong `package.json` (từ `R-08`) — không thêm thư viện mới.
- `HoiDapView.vue` chưa đổi sang dùng component mới ở hạng mục này — việc thay thế khối `<pre>`/`v-html` hiện có là phạm vi của `V-02` (phụ thuộc `V-01`).

## Ngoài phạm vi

- Thay thế cách `HoiDapView.vue` đang render markdown (là `V-02`).
- Toggle xem preview/mã nguồn (là `V-03`).
