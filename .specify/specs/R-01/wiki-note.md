# R-01 — wiki note

Đã làm: nối "Lịch sử hội thoại" thật trong sidebar Hỏi đáp.

File code chính:
- `app/ui/src/composables/useChat.ts`: thêm `loadConversation(id)` (gọi `GetConversation`, nạp
  `conversationId` + `messages`), và `reset()` (về khung chat trống, không xoá hội thoại ở BE).
- `app/ui/src/views/HoiDapView.vue`: `historyItems` giờ là `ref<Conversation[]>` nạp qua
  `ListConversations()` trong `onMounted`; bấm 1 mục gọi `openConversation(id)` → `loadConversation`;
  nút "Phiên hỏi đáp mới" gắn `@click="startNewSession"` → `resetChat()`; sau khi `submit()` thành
  công mà hội thoại vừa chuyển từ `conversationId === 0` sang có id thật → gọi lại `loadHistory()`
  để mục mới xuất hiện.

Quyết định/quy tắc mới:
- Quy ước phiên mới: `conversationId` giữ `0` cho tới khi `SendMessage` trả về id thật (BE tự tạo
  conversation ở lượt gửi đầu, không cần gọi `CreateConversation` riêng) — giữ nguyên hành vi sẵn có
  của `useChat`, không đổi hợp đồng IPC.
- `historyItems.title` dùng trực tiếp `Conversation.title` của BE.
- `active` của 1 mục lịch sử = `item.id === conversationId` (so sánh trực tiếp, không cần field
  `active` riêng trong dữ liệu).

Trang wiki nên cập nhật: `wiki/pages/kien-truc-ky-thuat.md` (quy ước useChat quản lý
conversationId/reset), `wiki/pages/nghiep-vu-cot-loi.md` (luồng Hỏi đáp: tải lịch sử + phiên mới).

Test: `app/ui/src/views/HoiDapView.spec.ts` — thêm 3 test case cho R-01 (bấm mục lịch sử tải đúng
tin nhắn + đánh dấu active, bấm "Phiên hỏi đáp mới" về trống, gửi câu đầu phiên mới refresh danh
sách). `npx vitest run`: 105/106 pass; 1 fail còn lại (`hiện panel "Chỉ số nổi bật" khi bấm link
trong câu trả lời`) là lỗi có sẵn từ trước (xác nhận bằng git stash về baseline, vẫn fail y hệt),
không liên quan tới R-01, không sửa trong PR này.
`npx vue-tsc --noEmit` và `npx eslint` trên các file đã sửa: pass.
