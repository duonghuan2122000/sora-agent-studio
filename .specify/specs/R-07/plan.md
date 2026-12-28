# Plan (chế độ gọn)

File sửa: `app/ui/src/views/HoiDapView.vue`
File test: `app/ui/src/views/HoiDapView.spec.ts`

Quyết định kỹ thuật: di chuyển `<ProcessingSteps v-if="sending" :steps="processingSteps" />` từ trước `v-for`
(`sora-chat-bubble`) xuống sau khối đóng của `v-for`, ngay trước `sora-chat-error-card` — giữ nguyên điều kiện
`v-if="sending"` và prop `:steps="processingSteps"`. Không đổi `useChat.ts`/BE.

Rủi ro/BR liên quan: không có logic auto-scroll trong `HoiDapView.vue`/`useChat.ts` hiện tại; tiêu chí "cuộn đúng vị
trí" được thỏa tự nhiên vì phần tử nay nằm cuối luồng DOM của khung chat (flex column, overflow auto).
