# Kế hoạch triển khai: State lỗi thật cho câu hỏi trong màn Hỏi đáp

**Mã PBI**: X-02
**Liên kết spec**: .specify/specs/X-02/spec.md
**Ngày tạo**: 2026-12-28

## File sẽ thêm/sửa

- `app/ui/src/composables/useChat.ts`: thêm `errorKind: Ref<'network'|'unknown'|null>`, lưu lại `{text, fileID}` của lần gửi thất bại gần nhất, thêm hàm `retry()`. Phân loại lỗi bằng hàm thuần `classifyChatError(message: string)` kiểm tra chuỗi con ("hết thời gian chờ", "không kết nối được" → `network`, còn lại → `unknown`).
- `app/ui/src/views/HoiDapView.vue`: thay `<div v-if="chatError">` bằng `<SoraChatErrorCard v-if="errorKind" :kind="errorKind" :message="chatError ?? undefined" @retry="retryLastQuestion" />`.
- Test: `app/ui/src/composables/useChat.spec.ts`, `app/ui/src/views/HoiDapView.spec.ts`.

## Quyết định kỹ thuật chính

- Phân loại lỗi mạng/không xác định làm **thuần ở FE**, dựa trên nội dung message lỗi mà BE đã trả (đã đủ phân biệt được qua chuỗi con có sẵn trong `internal/llm/llm.go`/`internal/embedding/embedding.go`) — không cần đổi kiểu lỗi ở BE (không có structured error type), tránh phá vỡ hợp đồng `SendMessage` vừa ổn định qua nhiều lượt sửa (M-09/X-01/M-10/A-05).
- `retry()` gọi lại đúng logic gửi (tái dùng phần thân `try/catch` của `send`, tách thành hàm nội bộ `doSend(text, fileID, isRetry)`), khi `isRetry=true` **không push thêm bong bóng câu hỏi mới** (đã có sẵn từ lần gửi đầu).
- Chỉ 1 thẻ lỗi tại 1 thời điểm: `errorKind`/`error` reset về `null` ngay khi bắt đầu `send()` mới hoặc `retry()`.

## Rủi ro

- `send()` hiện có nhánh markdown-intent (D-05) không qua `SendMessage` — nhánh đó không set `errorKind` (giữ nguyên hành vi báo lỗi cũ của nó qua `markdownFile.error`, không thuộc phạm vi X-02).
- Đảm bảo không phá vỡ các test `useChat.spec.ts`/`HoiDapView.spec.ts` đã có (đặc biệt test đang biết là pre-existing fail từ PR #82, không sửa thêm ngoài phạm vi).
