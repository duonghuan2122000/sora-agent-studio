# Kế hoạch triển khai: K3-05 — Xác nhận FE hiện banner lỗi crawl

File thêm/sửa:
- `app/ui/src/composables/useChat.spec.ts` — thêm test xác nhận: lỗi crawl → không có bong bóng trả lời giả trong `messages`, `errorKind`/`error` set đúng để banner hiện đúng nội dung thật.
- Không sửa code sản phẩm (`useChat.ts`, `HoiDapView.vue`, `sora-chat-error-card.vue`) trừ khi test phát hiện sai khác thật so với mô tả trong spec (dự kiến không có, theo đọc code ở bước spec).

Quyết định kỹ thuật chính:
- Dùng đúng pattern test có sẵn trong `useChat.spec.ts` (mock `SendMessage` reject bằng `Error`, gọi `chat.send(...)`, assert `chat.messages.value`/`chat.error`/`chat.errorKind`) — không cần mount component Vue thật (`HoiDapView.vue`) vì view chỉ bind thẳng props từ composable (`v-if="chatErrorKind"` + `:message="chatError"`), nên test ở tầng composable đã đủ chứng minh FR-001/FR-002 mà không cần agent-browser (không có thay đổi giao diện).
- Không cần ảnh chụp màn hình: hạng mục này không đổi UI/giao diện, chỉ xác nhận bằng unit test (theo nguyên tắc "chỉ chụp ảnh khi UI mới/thay đổi").

Rủi ro/điểm cần lưu ý:
- Nếu test phát hiện khoảng hở thật (vd banner cũ không bị xoá giữa 2 lần lỗi liên tiếp) → sửa `useChat.ts` tối thiểu để qua, cập nhật lại plan/tasks tương ứng.
