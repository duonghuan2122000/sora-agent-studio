# Tasks: R-03

- [x] T001 Bỏ guard `if fileID != 0` quanh 2 lệnh `emitProcessingStep("Soạn câu trả lời", ...)` trong `app/core/app.go` (`SendMessage`), cập nhật doc comment hàm.
- [x] T002 Cập nhật doc comment `ChatProcessingStep` ở `app/core/pkg/events/events.go` cho đúng hành vi mới (phát cả khi chat tự do).
- [x] T003 Cập nhật doc comment `CHAT_PROCESSING_STEP` ở `app/ui/src/shared/events.ts`.
- [x] T004 [P] Chạy `go test ./app/core/... -run TestSendMessage` — xác nhận các test hiện có (bao gồm `TestSendMessageWithoutFileKeepsPlainChat`) vẫn pass sau khi đổi.
- [x] T005 [P] Chạy `vitest run src/composables/useChat.spec.ts src/components/ProcessingSteps.spec.ts` + `vue-tsc --noEmit` + `eslint` cho các file FE đã sửa — xác nhận không có FE nào cần đổi thêm.
- [x] T006 Chụp/ghi bằng chứng test vào `.specify/specs/R-03/evidence/go-test.log` và `vitest.log`.
