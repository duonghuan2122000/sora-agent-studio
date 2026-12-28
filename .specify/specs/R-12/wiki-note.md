# Wiki note — R-12

Đã làm: thêm auto-scroll cho khung chat Hỏi đáp khi AI đang trả lời dạng stream (R-09).

File code chính: `app/ui/src/views/HoiDapView.vue`
(test: `app/ui/src/views/HoiDapView.spec.ts`, 2 case mới gắn tag R-12).

Quyết định/quy tắc mới:
- Thêm `ref` `chatRef` gắn vào `.sora-hoi-dap__chat`; `watch` trên
  `[messages.length, lastMessage.content]` để bắt cả tin nhắn mới lẫn nội dung đang
  cộng dồn trong lúc stream.
- Trước khi tự cuộn, kiểm tra người dùng có đang ở gần đáy không
  (`scrollHeight - scrollTop - clientHeight < 80px`, đo tại thời điểm trước khi DOM patch
  nội dung mới) — nếu không gần đáy (người dùng đã chủ động cuộn lên xem tin cũ) thì bỏ qua,
  không tự kéo xuống.
- Nếu gần đáy: `await nextTick()` rồi set `scrollTop = scrollHeight`.

Trang wiki nên cập nhật: `wiki/pages/nghiep-vu-cot-loi.md` (mục Hỏi đáp — hành vi stream) và
`wiki/pages/lo-trinh-va-lan.md` (đánh dấu R-12 xong trong lần đồng bộ tiếp theo).
