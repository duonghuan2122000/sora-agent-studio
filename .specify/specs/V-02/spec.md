# Đặc tả tính năng: Render Markdown thật cho nội dung file đã chuyển đổi

**Mã PBI**: V-02
**Hạng mục lộ trình**: V-02
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

`D-05` hiển thị nội dung file đã chuyển đổi sang Markdown bằng khối `<pre>` (text thô, còn ký tự `#`/`|`/`**`). `V-01` đã có component `sora-markdown-preview`. Cần thay khối `<pre>` đó bằng component này để nội dung hiện đúng dạng đã render (heading/bảng/in đậm...), giữ nguyên nút "Tải file .md".

## Kịch bản & luồng người dùng

### Luồng chính
Hỏi "xem nội dung file dạng markdown" → khối trả lời hiện nội dung đã render thành HTML (bảng/heading/in đậm hiện đúng thẻ), thay vì text thô. Nút "Tải file .md" vẫn hoạt động như cũ.

### Kịch bản chấp nhận
1. Nội dung markdown có heading/bảng/in đậm → hiện đúng dạng đã render, không còn ký tự `#`/`|`/`**` thô.
2. Bấm "Tải file .md" → vẫn tải đúng file `.md` như trước (hành vi không đổi).
3. Trường hợp có lỗi (`m.markdownFile.error`) → vẫn hiện thông báo lỗi như cũ, không đổi.

## Yêu cầu chức năng

- **FR-001**: Khối hiển thị nội dung file đã chuyển đổi sang Markdown PHẢI dùng component `sora-markdown-preview` (`V-01`) thay vì text thô.
- **FR-002**: Nút "Tải file .md" PHẢI giữ nguyên hành vi hiện có.
- **FR-003**: Trường hợp lỗi chuyển đổi PHẢI giữ nguyên cách hiển thị hiện có, không đổi.

## Tiêu chí thành công

- **SC-001**: Test xác nhận khối markdown file render qua `sora-markdown-preview` (không còn `<pre>` chứa text thô cho trường hợp thành công).
- **SC-002**: Test xác nhận nút "Tải file .md" vẫn gọi đúng hành vi tải cũ.
- **SC-003**: `vitest run` qua, không phá test cũ.

## Giả định

- Chỉ thay nơi hiển thị khối `markdownFile` trong `HoiDapView.vue` — không đổi cách render markdown cho câu trả lời AI thường (`renderMarkdown()`/`v-html` ở nhánh `role === 'assistant'`), giữ nguyên như `R-08`, ngoài phạm vi hạng mục này.

## Ngoài phạm vi

- Toggle xem preview/mã nguồn (là `V-03`).
- Hợp nhất `renderMarkdown()` của `HoiDapView.vue` vào `sora-markdown-preview` cho nhánh câu trả lời AI thường.
