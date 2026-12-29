# Kế hoạch triển khai: V-03 — Toggle xem preview/mã nguồn markdown

## File sẽ thêm/sửa

- `app/ui/src/views/HoiDapView.vue` — import `SoraTabs`; thêm `const markdownViewModes = ref<Record<number, string>>({})` (key = message id, value `'preview' | 'source'`, mặc định `'preview'` khi chưa có key qua `markdownViewModes.value[m.id] ?? 'preview'`); render `<sora-tabs :items="..." :active-key="..." @update:active-key="markdownViewModes[m.id] = $event" />` phía trên khối nội dung; `v-if` giữa `<sora-markdown-preview>` (khi `'preview'`) và `<pre>{{ content }}</pre>` (khi `'source'`).
- `app/ui/src/views/HoiDapView.spec.ts` — thêm test: mặc định preview, bấm tab "Mã nguồn" → hiện text thô, bấm lại "Preview" → về render; 2 khối độc lập.
- `.specify/specs/V-03/evidence/summary.md`.

## Quyết định kỹ thuật chính

1. State toggle là `Record<number, string>` theo `message.id`, không lưu vào message object (không đổi `ChatMessage` type ở `useChat.ts`) — giữ nguyên hợp đồng dữ liệu, chỉ thêm UI state cục bộ trong view.
2. Mã nguồn thô hiển thị lại bằng `<pre>` (như trước `V-02`) khi ở mode `'source'` — tái dùng style `.sora-hoi-dap__markdown-block` sẵn có (thêm lại `white-space: pre-wrap` có điều kiện qua class riêng, hoặc style trực tiếp trên `<pre>`).
3. Dùng `sora-tabs` với 2 item cố định `[{key:'preview',label:'Preview'},{key:'source',label:'Mã nguồn'}]` — không tạo component toggle riêng.

## Rủi ro / điểm cần chú ý

- `markdownViewModes` không reset khi đổi hội thoại (giống các state cục bộ khác) — chấp nhận được vì key theo `message.id` (id khác nhau giữa các hội thoại/tin nhắn thật, không đụng nhau); test tập trung vào 1 phiên hiện tại theo đúng giả định của spec.
