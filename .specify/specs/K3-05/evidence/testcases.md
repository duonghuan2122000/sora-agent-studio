# Test cases: K3-05 — Xác nhận FE hiện banner lỗi crawl rõ ràng

## T001 — Rà soát test hiện có
- `useChat.spec.ts` đã có `'lỗi crawl URL thật (K3-03) hiện đúng message thật...'` (xác nhận `error`/`errorKind`) nhưng chưa assert trực tiếp `messages` không có bong bóng giả — bổ sung ở T002.

## T002/T003 — Test mới: lỗi crawl không để lại bong bóng trả lời giả
- Input: mock `SendMessage` reject với lỗi crawl thật (`'lấy nội dung trang "https://example.com" thất bại: tải trang thất bại: timeout'`), gọi `chat.send('xem giúp https://example.com')`
- Expected: `messages` chỉ còn đúng 1 phần tử, role `user` (không có bong bóng `assistant` giả); `error.value` đúng message thật; `errorKind.value === 'unknown'`
- Actual: khớp — PASS (`'lỗi crawl không để lại bong bóng trả lời giả, chỉ còn message user (K3-05)'`)

## T004 — Không cần sửa code
- Đọc code `useChat.ts`/`HoiDapView.vue`/`sora-chat-error-card.vue` ở bước spec và chạy test T002 đều xác nhận hành vi đã đúng từ `K-05`/`X-02`/`K3-03` — không phát hiện sai khác, không cần sửa code sản phẩm.

## Log chạy test (tổng kết)

```
 RUN  v5.1.2 C:/work/dbhuan/sora-agent-studio/app/ui

 Test Files  1 passed (1)
      Tests  21 passed (21)
```
Toàn bộ 21 test trong `useChat.spec.ts` pass, không hồi quy.
