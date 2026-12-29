# Bằng chứng: V-02 — Render Markdown thật cho nội dung file đã chuyển đổi

## File sửa

- `app/ui/src/views/HoiDapView.vue` — import `SoraMarkdownPreview`; thay `<pre class="sora-hoi-dap__markdown-block">{{ m.markdownFile.content }}</pre>` bằng `<sora-markdown-preview class="sora-hoi-dap__markdown-block" :source="m.markdownFile.content" />`; bỏ `white-space: pre-wrap` khỏi SCSS của class đó (không còn phù hợp khi nội dung là HTML đã render, không phải text node).
- `app/ui/src/views/HoiDapView.spec.ts` — thêm mock `GetOrConvert`/`ExportMarkdownFile`, thêm test mới.

## T002 — test mới

```
'xem nội dung file dạng markdown → render qua sora-markdown-preview, không còn text thô; tải file vẫn gọi ExportMarkdownFile (V-02)'
```

- Hỏi "cho tôi xem nội dung file này dưới dạng markdown" với nội dung mock `## Tiêu đề\n\n| A | B |\n|---|---|\n| 1 | 2 |` → khối `.sora-hoi-dap__markdown-block` có `<h2>Tiêu đề</h2>` và `<table>`, không còn text thô `##`/`|`.
- Bấm nút "Tải file .md" → `ExportMarkdownFile` được gọi đúng `(5, 'bao-cao.md')` — hành vi tải không đổi.

**SC-001/SC-002 đạt**.

## T003 — toàn bộ `app/ui`

```
vue-tsc --noEmit  → không lỗi
eslint .          → 0 lỗi (2 warning vue/no-v-html pre-existing, không liên quan trực tiếp đến thay đổi này)
vitest run        → 142/142 pass (29 test file, tăng từ 141/141 trước V-02, không phá test cũ)
```

**SC-003 đạt**.

## FR → kết quả

- FR-001 (dùng `sora-markdown-preview`): thay thế trực tiếp trong template.
- FR-002 (giữ nguyên nút tải): test xác nhận `ExportMarkdownFile` vẫn gọi đúng tham số như trước.
- FR-003 (giữ nguyên nhánh lỗi): không đổi `v-if="m.markdownFile.error"` — chỉ đổi nhánh `v-else`.
