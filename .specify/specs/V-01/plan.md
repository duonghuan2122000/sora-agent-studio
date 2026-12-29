# Kế hoạch triển khai: V-01 — Component render Markdown dùng chung

## File sẽ thêm/sửa

- `app/ui/src/components/sora-markdown-preview/sora-markdown-preview.vue` (mới) — prop `source: string`, computed `html = DOMPurify.sanitize(marked.parse(source, { async: false }))`, render `v-html` trong `<div class="sora-markdown-preview">`.
- `app/ui/src/components/sora-markdown-preview/sora-markdown-preview.scss` (mới) — style heading/bold/list/table theo biến màu/typography sẵn có (`_variables.scss`), BEM `sora-markdown-preview__*`.
- `app/ui/src/components/sora-markdown-preview/sora-markdown-preview.spec.ts` (mới) — test heading/bold/list/table render đúng thẻ; test `<script>`/`onerror=` bị loại bỏ; test rỗng.
- `.specify/specs/V-01/evidence/summary.md`.

## Quyết định kỹ thuật chính

1. Tái dùng đúng cặp `marked`+`dompurify` đã có (`package.json`, từ `R-08`) — không thêm dependency.
2. Logic giống hệt `renderMarkdown()` của `HoiDapView.vue` (`DOMPurify.sanitize(marked.parse(content, { async: false }))`) — tách thành component riêng, không đổi hành vi.
3. Không đổi `HoiDapView.vue` ở hạng mục này (đúng "Ngoài phạm vi" của spec) — việc thay thế là `V-02`.
4. Style bảng/heading dùng biến có sẵn trong `_variables.scss` (màu, font-size) — không hard-code màu mới.

## Rủi ro / điểm cần chú ý

- Không có rủi ro đáng kể — logic đã được chứng minh hoạt động đúng ở `R-08`, chỉ tách ra thành component.
