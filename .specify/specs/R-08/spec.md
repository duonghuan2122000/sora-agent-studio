# Đặc tả tính năng: Hiển thị định dạng markdown trong câu trả lời của AI

**Mã PBI**: R-08
**Hạng mục lộ trình**: R-08
**Ngày tạo**: 2026-12-28
**Trạng thái**: Nháp (chế độ gọn, `--batch`)

## Mô tả tổng quan

`sora-chat-bubble` hiện render `{{ m.content }}` dạng text thuần (interpolation) cho mọi tin
nhắn, nên `**in đậm**`, danh sách, tiêu đề... AI trả về hiện nguyên ký tự markdown thay vì định
dạng thật.

## Luồng chính

1. Người dùng hỏi 1 câu mà model trả lời có markdown (in đậm, danh sách có thứ tự/không thứ
   tự, tiêu đề...).
2. Bong bóng trả lời hiện đúng định dạng (bold/list/heading thật), không hiện ký tự thô
   `**`/`-`/`#`.
3. Tin nhắn của user vẫn hiển thị text thuần như cũ (không áp dụng markdown).

## Tiêu chí xong (nguyên văn lộ trình)

Hỏi 1 câu mà model trả lời có markdown (in đậm, danh sách có thứ tự/không thứ tự, tiêu đề...)
→ bong bóng trả lời hiện đúng định dạng (bold/list/heading thật), không hiện ký tự `**`/`-`/`#`
thô; chưa có thư viện markdown nào trong `app/ui` — cần thêm dependency (ưu tiên thư viện nhỏ,
không phụ thuộc DOM parser nặng) khi thi công; không áp dụng cho tin nhắn của user (chỉ áp dụng
cho `role === 'assistant'`).

## Phạm vi

Chỉ gồm đúng hạng mục này (FE). Không đổi props/API của `sora-chat-bubble`, chỉ đổi phần nội
dung slot bên trong ở `HoiDapView.vue`. Không áp dụng markdown-render cho nhánh `m.markdownFile`
(D-05, dùng `<pre>` để xem nguyên văn file .md) — giữ nguyên `<pre>`.

## Quyết định kỹ thuật tự chọn (không có người dùng tương tác trực tiếp)

- Thư viện markdown: **`marked`** (nhỏ, phổ biến, không cần plugin phức tạp, hỗ trợ sẵn
  bold/italic/list/heading/code).
- Sanitize XSS: **`dompurify`** lọc HTML sau khi `marked.parse()`, trước khi đưa vào `v-html`.
  Nội dung đến từ model LLM không đáng tin cậy tuyệt đối nên luôn sanitize dù là model local.

## Ngoài phạm vi

- Không đổi cách hiển thị `m.markdownFile` (giữ `<pre>`).
- Không thêm cú pháp markdown mở rộng (bảng, math...) ngoài tập cơ bản `marked` hỗ trợ sẵn.
