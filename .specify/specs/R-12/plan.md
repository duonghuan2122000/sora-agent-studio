# Plan R-12

File sửa: `app/ui/src/views/HoiDapView.vue` (chỉ file này).

Quyết định kỹ thuật:
- Thêm `ref` `chatRef` gắn vào `.sora-hoi-dap__chat`.
- `watch` trên `[messages.length, lastMessage.content]` (bắt cả tin nhắn mới và nội dung
  đang stream cộng dồn vào `streamingMessage.content`).
- Trước khi cuộn, kiểm tra `isNearBottom`: `scrollHeight - scrollTop - clientHeight < 80px`
  đo tại thời điểm DOM còn chưa patch nội dung mới (giữ được ý định người dùng đã cuộn lên hay
  chưa trước khi nội dung mới chèn vào) — tôn trọng yêu cầu không kéo ngược khi user đang xem lại.
- Nếu gần đáy: `await nextTick()` rồi set `scrollTop = scrollHeight`.

Rủi ro: không có test jsdom nào mô phỏng scrollHeight/clientHeight mặc định (luôn 0) nên viết
test chủ yếu assert hàm `isNearBottom`/hành vi gọi scrollTop qua mock thuộc tính DOM.
