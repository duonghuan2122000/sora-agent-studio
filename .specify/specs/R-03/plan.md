# Plan: R-03 (chế độ gọn)

## File sửa

- `app/core/app.go` — bỏ guard `if fileID != 0` quanh 2 lệnh `emitProcessingStep("Soạn câu trả lời", ...)` trong `SendMessage`; cập nhật doc comment.
- `app/core/pkg/events/events.go` — cập nhật doc comment `ChatProcessingStep` cho đúng hành vi mới.
- `app/ui/src/shared/events.ts` — cập nhật doc comment `CHAT_PROCESSING_STEP`.

## Quyết định kỹ thuật

- Không đổi chữ ký `SendMessage` (giữ hợp đồng IPC hiện có theo yêu cầu).
- FE không cần đổi: `useChat.ts` lắng nghe `CHAT_PROCESSING_STEP` vô điều kiện, push vào `processingSteps`; `HoiDapView.vue` render `ProcessingSteps` khi `sending` — tự động hoạt động đúng khi BE phát event trong nhánh không file.
- Không thêm bước "Đọc nội dung file"/"Tìm đoạn liên quan" cho nhánh chat tự do (không áp dụng, không có file).

## Rủi ro / BR liên quan

- BR liên quan: nghiệp vụ Hỏi đáp (docs/nghiep-vu.md mục 3.1) — không đổi.
- Rủi ro thấp: thay đổi chỉ bỏ điều kiện emit, không đổi logic gọi LLM/lưu lịch sử.
