# Spec

**Mã PBI**: R-07
**Hạng mục lộ trình**: R-07

## Mô tả

Sửa vị trí khối "đang xử lý" (`ProcessingSteps`) trong khung chat của `HoiDapView.vue`. Trước đây component được đặt
**trước** `v-for` render tin nhắn, nên luôn cố định ở đầu khung chat, không bám theo tin nhắn user vừa gửi.

## Phạm vi

- FE, 1 giờ.
- Phụ thuộc: M-03, R-03 (đều ✅).
- Chỉ sửa vị trí render trong template của `HoiDapView.vue`, không đổi logic `useChat.ts`/BE.

## Tiêu chí xong

Gửi 1 câu hỏi → khối "đang xử lý" xuất hiện ngay dưới bong bóng câu hỏi vừa gửi (không nằm cố định ở đầu khung chat);
cuộn xuống đúng vị trí khi khung chat dài.

Ghi chú: khung chat `.sora-hoi-dap__chat` không có logic auto-scroll riêng (không tìm thấy `scrollTop`/`scrollIntoView`
nào trong code) — trình duyệt tự giữ vị trí cuộn theo luồng DOM bình thường; vì `ProcessingSteps` nay nằm cuối danh
sách (ngay trước `sora-chat-error-card`), nó tự nhiên xuất hiện ở cuối khung chat như các tin nhắn khác.
