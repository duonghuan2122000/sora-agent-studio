# Bằng chứng: V-01 — Component render Markdown dùng chung

## File thêm

- `app/ui/src/components/sora-markdown-preview/{sora-markdown-preview.vue,.scss,.spec.ts}` — prop `source: string`, computed `html = DOMPurify.sanitize(marked.parse(source, { async: false }))` (logic giống hệt `renderMarkdown()` của `HoiDapView.vue`, R-08), style BEM dùng biến có sẵn.

## T003 — `vitest run` (file mới)

```
Test Files  1 passed (1)
Tests       7 passed (7)
```

- heading, bold, list, table render đúng thẻ HTML (`<h1>`, `<strong>`, `<li>`×2, `<table>`/`<td>`×2).
- `<script>alert(1)</script>` bị loại bỏ hoàn toàn, text còn lại vẫn hiện đúng.
- `onerror="alert(1)"` bị loại bỏ khỏi thuộc tính.
- source rỗng → không lỗi, render div rỗng.

**SC-001/SC-002 đạt**.

## T004 — toàn bộ `app/ui`

```
vue-tsc --noEmit  → không lỗi
eslint .          → 0 lỗi (2 warning vue/no-v-html: HoiDapView.vue pre-existing + sora-markdown-preview.vue mới — cả hai đều sanitize bằng DOMPurify trước khi v-html, đúng pattern đã chấp nhận từ R-08)
vitest run        → 141/141 pass (29 test file, tăng từ 134/134 trước V-01, không phá test cũ)
```

**SC-003 đạt**.

## FR → kết quả

- FR-001/FR-002 (component dùng chung, hỗ trợ GFM): `marked.parse(source, { async: false })` — test table/list xác nhận GFM hoạt động.
- FR-003 (sanitize chống XSS): `DOMPurify.sanitize(...)` — test script/onerror xác nhận.
- FR-004 (tái dùng biến/BEM, không thêm lib ngoài): scss dùng `_variables.scss` có sẵn, không thêm dependency mới trong `package.json`.
