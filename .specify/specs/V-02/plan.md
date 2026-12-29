# Kế hoạch triển khai: V-02 — Render Markdown thật cho file đã chuyển đổi

## File sẽ thêm/sửa

- `app/ui/src/views/HoiDapView.vue` — import `SoraMarkdownPreview`, thay `<pre class="sora-hoi-dap__markdown-block">{{ m.markdownFile.content }}</pre>` bằng `<sora-markdown-preview :source="m.markdownFile.content" />`. Giữ nguyên nhánh lỗi (`m.markdownFile.error`) và nút "Tải file .md".
- `app/ui/src/views/HoiDapView.spec.ts` hoặc `HoiDapView.layout.spec.ts` — thêm test: mount với message có `markdownFile.content` chứa markdown (ví dụ heading) → tìm thấy thẻ render tương ứng (`h1`), không còn `<pre>` chứa text thô; test nút tải vẫn gọi `ExportMarkdownFile`.
- `.specify/specs/V-02/evidence/summary.md`.

## Quyết định kỹ thuật chính

1. Chỉ đổi 1 dòng template (`<pre>` → `<sora-markdown-preview>`) — không đổi style class bọc ngoài, không đổi logic `downloadMarkdown`/lỗi.
2. Không hợp nhất với `renderMarkdown()` của nhánh assistant — giữ đúng phạm vi spec.

## Rủi ro / điểm cần chú ý

- Cần đảm bảo `.sora-hoi-dap__markdown-block` (class cũ của `<pre>`) không còn dùng ở nơi khác trước khi để thừa trong SCSS (không bắt buộc xoá, nhưng kiểm tra).
