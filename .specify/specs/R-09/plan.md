# Plan: R-09 (chế độ gọn)

**File sửa**: `app/ui/src/composables/useChat.ts` (chỉ FE — BE đã đúng, không sửa `app/core/`).

**Quyết định kỹ thuật chính**:
- Bỏ biến closure `streamingMessage: ChatMessage | null` mutate trực tiếp; thay bằng
  `streamingIndex: number` (-1 = không có lượt stream) trỏ vị trí trong `messages.value`.
- Mỗi lần nhận `chat:stream-chunk`: đọc `messages.value[streamingIndex]` (qua proxy reactive
  của mảng, không qua bản sao rời), mutate `.content` trên chính object đó → Vue track/trigger
  đúng, DOM vẽ lại ngay theo từng chunk.
- `doSend`: push bong bóng tạm → lưu `streamingIndex = messages.value.length - 1`; khi
  `SendMessage` resolve/reject, `splice` bằng index này; `finally` reset `streamingIndex = -1`.
  Không đổi hành vi các nhánh lỗi/so khớp conversationId.

**Điểm rủi ro / BR liên quan**: `R-04` (hợp đồng event không đổi), nguy cơ nếu người dùng gửi
câu hỏi mới trong lúc đang stream (chặn sẵn bởi `sending`, không phát sinh thêm rủi ro).
