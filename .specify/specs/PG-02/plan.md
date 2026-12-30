# Kế hoạch triển khai: PG-02

## File sẽ sửa

- `app/ui/src/composables/useChat.ts`:
  - Thêm state `hasMore` (ref boolean, mặc định `false`), `loadingConversation` (ref boolean — đang mở hội thoại), `loadingMore` (ref boolean — đang tải thêm tin cũ).
  - `loadConversation(id)`: set `loadingConversation=true` trước khi gọi `GetConversation(id, 0, 0)`, set `hasMore = detail.hasMore`, set `loadingConversation=false` ở `finally`.
  - Thêm `loadMoreHistory()`: nếu `!hasMore || loadingMore.value || messages.value.length===0` thì return sớm; lấy `beforeMessageID = messages.value[0].id`; gọi `GetConversation(conversationId.value, beforeMessageID, 20)`; nối `detail.messages` vào đầu `messages.value`; cập nhật `hasMore = detail.hasMore`; set `loadingMore` true/false quanh await.
  - `reset()`: thêm reset `hasMore=false`.
  - Export thêm `hasMore`, `loadingConversation`, `loadingMore`, `loadMoreHistory`.

- `app/ui/src/views/HoiDapView.vue`:
  - Destructure thêm `hasMore, loadingConversation, loadingMore, loadMoreHistory` từ `useChat`.
  - Template: `v-if="loadingConversation"` hiện `<sora-spinner />` (căn giữa khung chat) thay vì danh sách tin nhắn.
  - Gắn `@scroll` lên `chatRef` (hoặc `onMounted` thêm event listener thủ công nếu template đã dùng `ref` thuần, ưu tiên `@scroll` trực tiếp trong template cho đơn giản): khi `el.scrollTop` gần 0 (ngưỡng nhỏ, vd `< 40px`) và `hasMore && !loadingMore` → gọi `loadMoreHistory()`.
  - Giữ vị trí cuộn khi nối tin nhắn cũ vào đầu: trước khi gọi `loadMoreHistory()`, lưu `scrollHeightBefore = chatRef.value.scrollHeight`; sau khi `messages` cập nhật (watch hoặc `await nextTick()` ngay sau khi `loadMoreHistory()` resolve), set `chatRef.value.scrollTop = chatRef.value.scrollTop + (chatRef.value.scrollHeight - scrollHeightBefore)`.
  - Thêm chỉ báo nhỏ (`<sora-spinner />` nhỏ hoặc dòng text) ở đầu danh sách tin nhắn khi `loadingMore` để báo đang tải thêm (không thay cả khung chat như lúc mở hội thoại).
  - **Quan trọng**: không để watch tự-cuộn-xuống-đáy (R-12, dựa trên `messages.value.length`) kích hoạt nhầm khi tải thêm tin cũ (chỉ áp dụng khi tin nhắn mới được *thêm vào cuối*, không phải đầu) — thêm điều kiện loại trừ hoặc đặt đúng thứ tự cập nhật state để watch R-12 không chạy trong lúc `loadingMore`.

## Quyết định kỹ thuật

- Dùng `sora-spinner` có sẵn (chưa dùng ở đâu trong code) cho cả 2 trạng thái tải (mở hội thoại: spinner lớn giữa khung chat; tải thêm: spinner nhỏ ở đầu danh sách) — không tạo component mới.
- Giữ vị trí cuộn bằng công thức `scrollTop_mới = scrollTop_cũ + (scrollHeight_mới - scrollHeight_cũ)` — kỹ thuật chuẩn cho infinite-scroll-lên-trên, không cần thư viện.
- Không đổi `App.GetConversation`/BE — đã xong ở PG-01.

## Rủi ro / lưu ý

- Watch R-12 (tự cuộn xuống đáy khi tin nhắn mới) theo dõi `messages.value.length` — cần đảm bảo không chạy khi `loadMoreHistory` chèn tin nhắn vào đầu (nếu không sẽ nhảy xuống đáy ngay sau khi vừa tải thêm, ngược với FR-003). Xử lý bằng cách không gọi watch callback đó trong nhánh tải thêm (dùng cờ hoặc tách watch riêng theo đúng data phụ thuộc).
- Test (`vitest`/jsdom) không tính layout thật (`scrollHeight` luôn 0 trong jsdom mặc định) — test xác nhận hành vi gọi đúng API (`GetConversation` với tham số đúng), cập nhật đúng `messages`/`hasMore`, không gọi chồng khi đang tải, thay vì đo pixel cuộn thật (để lại cho việc xác nhận bằng `agent-browser` ở evidence).
