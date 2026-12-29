# Bằng chứng: V-03 — Toggle xem preview/mã nguồn markdown

## File sửa

- `app/ui/src/views/HoiDapView.vue` — import `SoraTabs`; thêm `markdownViewModes` (`Record<number, string>`, key = index trong `messages`, vì `m.id` luôn 0); render `<sora-tabs>` 2 item (`preview`/`source`) trên khối `markdownFile`, v-if giữa `<sora-markdown-preview>` và `<pre class="...--source">`. SCSS thêm `.sora-hoi-dap__markdown-tabs` + `.sora-hoi-dap__markdown-block--source` (`white-space: pre-wrap`).
- `app/ui/src/views/HoiDapView.spec.ts` — thêm test T002.

## T002 — test mới

```
'toggle preview/mã nguồn trên khối markdown file, độc lập giữa 2 khối (V-03)'
```

- Hỏi 2 lần "xem dạng markdown" → 2 khối, cả 2 mặc định preview (có `<h2>`).
- Bấm tab "Mã nguồn" ở khối đầu → khối đó đổi thành `<pre>` chứa text thô `## Tiêu đề`; khối thứ 2 **vẫn** ở preview (độc lập — FR-004).
- Bấm lại "Preview" ở khối đầu → quay về render đúng (`<h2>`).

**SC-001, SC-002 đạt**.

## T003 — toàn bộ `app/ui`

```
vue-tsc --noEmit  → không lỗi
eslint .          → 0 lỗi (2 warning vue/no-v-html pre-existing)
vitest run        → 143/143 pass (29 test file, tăng từ 142/142 trước V-03)
```

**SC-003 đạt**.

## FR → kết quả

- FR-001/FR-002/FR-003 (toggle dùng `sora-tabs`, mặc định preview): implement đúng, test xác nhận.
- FR-004 (độc lập giữa các khối): test xác nhận bấm 1 khối không ảnh hưởng khối còn lại.
- FR-005 (nút tải không đổi): logic `downloadMarkdown` không sửa, test V-02 cũ vẫn pass nguyên.
