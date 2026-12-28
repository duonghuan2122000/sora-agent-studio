# Plan: M-05 — ChatErrorCard.vue (chế độ gọn)

## File thêm/sửa

- `app/ui/src/components/sora-chat-error-card/sora-chat-error-card.vue` (mới) — component chính
- `app/ui/src/components/sora-chat-error-card/sora-chat-error-card.scss` (mới) — style BEM `sora-chat-error-card`
- `app/ui/src/components/sora-chat-error-card/sora-chat-error-card.spec.ts` (mới) — test Vitest

## Quyết định kỹ thuật

- Theo đúng convention `sora-button`: `<script setup>` + `withDefaults(defineProps<...>())`, style riêng import từ `../../styles/variables`.
- Props: `kind: 'network' | 'unknown'`, `message?: string` (override mô tả, mặc định lấy theo `kind`), `errorCode?: string` (chỉ dùng cho `unknown`, mặc định `ERR_AGENT_0x7F` theo prototype).
- Emit: `retry` (không kèm payload — nơi gọi tự biết câu hỏi trước đó cần gửi lại), `view-detail` (chỉ phát khi `kind === 'unknown'` và người dùng bấm "Xem chi tiết lỗi"; xử lý thật ngoài phạm vi).
- Icon dùng inline SVG lấy từ `prototype/Main.dc.html` (wifi-off cho mạng, alert-triangle cho unknown) để khớp đúng prototype.
- Màu nền/viền dùng biến có sẵn `$color-danger`, `$color-danger-soft` trong `_variables.scss` (không tạo biến mới).
- Không đăng ký global component — dùng kiểu import trực tiếp như các `sora-*` khác hiện có (chưa thấy có barrel file `components/index.ts`).

## Rủi ro / BR liên quan

- Phụ thuộc M-01 (khung view Hỏi đáp), C-01 (sora-button) đều đã ✅ — không rủi ro phụ thuộc.
- Rủi ro duy nhất: nội dung text/icon lệch so với prototype — giảm thiểu bằng cách copy nguyên văn text + path SVG từ `prototype/Main.dc.html` dòng 250-293.
- Không đụng IPC/events/types dùng chung (component thuần UI, props/emit nội bộ) → không có điểm xung đột làn khác.
