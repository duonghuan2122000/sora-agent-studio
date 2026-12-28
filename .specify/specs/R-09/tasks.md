## Tasks: R-09

- [x] T001 Đọc `app/core/internal/llm/llm.go` (`ChatStream`) và `app/core/app.go`
      (`SendMessage`/`emitChatStreamChunk`) xác nhận BE emit đúng thời điểm, không phải nguyên
      nhân.
- [x] T002 Sửa `app/ui/src/composables/useChat.ts`: thay `streamingMessage` (biến closure
      object thường) bằng `streamingIndex` trỏ vào `messages.value`, mutate `.content` qua
      `messages.value[streamingIndex]`.
- [x] T003 [P] Viết test mount component thật (`@vue/test-utils`) trong
      `app/ui/src/composables/useChat.spec.ts` chứng minh DOM cập nhật ngay sau từng
      `chat:stream-chunk`, không dồn 1 lần.
- [x] T004 Chạy `vitest run`, `eslint`, `vue-tsc --noEmit` cho `app/ui`; ghi kết quả vào
      `.specify/specs/R-09/evidence/`.
