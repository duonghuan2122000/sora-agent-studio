# Wiki note: R-03

**Đã làm**: Chat tự do (không chọn file ngữ cảnh) giờ cũng hiện khối "đang xử lý" tối thiểu 1 bước ("Soạn câu trả lời": doing → done) trong lúc chờ LLM trả lời, thay vì chỉ hiện khi có file ngữ cảnh (A-05).

**File code chính**:
- `app/core/app.go` (`App.SendMessage`) — bỏ điều kiện `fileID != 0` quanh emit "Soạn câu trả lời"; emit vô điều kiện cho mọi câu hỏi.
- `app/core/pkg/events/events.go`, `app/ui/src/shared/events.ts` — cập nhật doc comment event `ChatProcessingStep`/`CHAT_PROCESSING_STEP`.

**Quyết định/quy tắc mới**:
- Event `chat:processing-step` giờ luôn phát tối thiểu bước "Soạn câu trả lời" trong `SendMessage`, bất kể `fileID`. Nhánh có file vẫn giữ nguyên các bước "Đọc nội dung file"/"Tìm đoạn liên quan" trước đó (A-05).
- Không đổi hợp đồng `SendMessage` (tham số/kiểu trả về giữ nguyên).
- FE (`useChat.ts`, `ProcessingSteps.vue`, `HoiDapView.vue`) không cần sửa — logic render đã tổng quát theo `processingSteps` rỗng/không rỗng.

**Trang wiki nên cập nhật**: `wiki/pages/nghiep-vu-cot-loi.md` (mục Hỏi đáp — UX loading) và `wiki/pages/kien-truc-ky-thuat.md` (mô tả event `ChatProcessingStep`, nếu có đoạn mô tả cũ ghi "chỉ phát khi có file").
