# Wiki note: M-05 — ChatErrorCard.vue

- Đã làm: component `SoraChatErrorCard` (2 biến thể `network`/`unknown`), hiển thị thẻ lỗi thay câu trả lời khi thất bại, nút "Thử lại" phát emit `retry`; biến thể `unknown` có thêm nút "Xem chi tiết lỗi" phát emit `view-detail`.
- File code chính:
  - `app/ui/src/components/sora-chat-error-card/sora-chat-error-card.vue`
  - `app/ui/src/components/sora-chat-error-card/sora-chat-error-card.scss`
  - `app/ui/src/components/sora-chat-error-card/sora-chat-error-card.spec.ts`
- Quyết định/quy tắc mới:
  - Props: `kind: 'network' | 'unknown'`, `message?: string` (override mô tả mặc định), `errorCode?: string` (mặc định `ERR_AGENT_0x7F`, chỉ hiển thị khi `kind === 'unknown'`).
  - Component chỉ emit `retry`/`view-detail`, không tự gọi lại API — việc nối state lỗi thật thuộc X-02.
  - Theo đúng convention `sora-button` (script setup + withDefaults, style riêng `.scss` import biến từ `../../styles/variables`).
- Trang wiki nên cập nhật: `wiki/pages/prototype-ui.md` (thêm `sora-chat-error-card` vào danh sách component đã thi công), `wiki/pages/lo-trinh-va-lan.md` (M-05 → ✅, X-02 còn phụ thuộc component này).
