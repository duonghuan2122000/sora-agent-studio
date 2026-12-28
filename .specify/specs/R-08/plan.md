# Kế hoạch triển khai: R-08

## File thêm/sửa

- `app/ui/package.json`, `app/ui/package-lock.json` — thêm `marked`, `dompurify`.
- `app/ui/src/views/HoiDapView.vue`:
  - import `marked`, `DOMPurify`.
  - hàm `renderMarkdown(content: string): string` = `DOMPurify.sanitize(marked.parse(content, { async: false }))`.
  - trong vòng `v-for` bong bóng chat: `m.role === 'assistant'` → `<div class="sora-hoi-dap__markdown" v-html="renderMarkdown(m.content)" />`; ngược lại giữ `{{ m.content }}` text thuần.
  - không đổi nhánh `m.markdownFile` (vẫn `<pre>`).
  - thêm SCSS tối thiểu `.sora-hoi-dap__markdown` (margin cho `p`/`ul`/`ol`/heading/`code`) để không vỡ layout.
- `app/ui/src/views/HoiDapView.spec.ts` — thêm 1 test: assistant render markdown thật (bold/list), user giữ text thô, HTML nguy hiểm (`onerror`) bị lọc.

## Quyết định kỹ thuật

- `marked` (parser markdown nhỏ, không phụ thuộc DOM) + `dompurify` (sanitize HTML trước `v-html`) — xem spec.md mục "Quyết định kỹ thuật tự chọn".
- `marked.parse(content, { async: false })` để giữ kiểu trả về là `string` đồng bộ (tránh `Promise<string>` do cấu hình async mặc định ở bản mới).

## Rủi ro / BR liên quan

- XSS: nội dung AI không đáng tin → luôn qua `DOMPurify.sanitize` trước `v-html`.
- Không được áp dụng markdown-render cho nhánh xem file `.md` gốc (D-05) — đã kiểm tra, nhánh đó tách riêng bằng `<pre>`, không bị ảnh hưởng.
