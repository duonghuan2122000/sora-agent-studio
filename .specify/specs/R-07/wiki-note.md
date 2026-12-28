# Wiki note — R-07

Đã làm: di chuyển `<ProcessingSteps>` trong `app/ui/src/views/HoiDapView.vue` từ trước `v-for` (render tin nhắn)
xuống sau khối đóng `v-for`, ngay trước `sora-chat-error-card`. Khối "đang xử lý" giờ bám theo tin nhắn vừa gửi
(xuất hiện cuối khung chat) thay vì cố định đầu khung chat. Giữ nguyên `v-if="sending"` và prop `:steps`.

File code chính:
- `app/ui/src/views/HoiDapView.vue` (template, không đổi `<script>`/logic)
- `app/ui/src/views/HoiDapView.spec.ts` (thêm test mới)

Quyết định/quy tắc mới: không có — chỉ là sửa vị trí render, không có auto-scroll riêng trong code (khung chat
`.sora-hoi-dap__chat` dựa vào luồng DOM tự nhiên, `overflow: auto`).

Trang wiki nên cập nhật: `wiki/pages/prototype-ui.md` hoặc `wiki/pages/kien-truc-ky-thuat.md` (phần UI màn Hỏi đáp)
nếu có mô tả cụ thể về vị trí `ProcessingSteps` — chỉ cần sửa 1 câu nếu có đề cập sai vị trí cũ.
