# Bằng chứng test: R-04 Streaming câu trả lời AI

## T004 — Unit test `llm.ChatStream` (`app/core/internal/llm/llm_test.go`)

- `TestChatStreamSuccess`: mock SSE server trả 2 chunk + 1 chunk usage-only + `[DONE]` → expected `onChunk` gọi đúng 2 lần với `"chào"`/` "bạn"`, `Content == "chào bạn"`, `UsageTokens == 7`. **PASS**
- `TestChatStreamInvalidChunkJSON`: chunk JSON hỏng → expected error. **PASS**
- `TestChatStreamEmptyBaseURL`: base URL rỗng → expected error. **PASS**

## T006 — Unit test `SendMessage` streaming (`app/core/app_test.go`)

- Toàn bộ test `SendMessage` hiện có (`TestSendMessageSuccess`, `TestSendMessageWithoutFileKeepsPlainChat`, `TestSendMessageWithSmallFileUsesDirectContext`, `TestSendMessageWithLargeFileUsesTopKChunksAndReusesEmbeddings`, `TestSendMessageContextUsageAccumulates`, `TestSendMessageInsertsSystemPrompt`, `TestSendMessageEmptySystemPromptNotInserted`, `TestSendMessageTrimsHistoryOverTokenBudget`, `TestSendMessageNoDefaultConnection`, `TestSendMessageModelError`) được cập nhật mock server sang trả response SSE (`sseChat` helper) thay vì JSON không-stream — input/expected giữ nguyên như trước (message lưu DB, ContextUsage cộng dồn, system prompt, cắt lịch sử theo budget, lỗi khi không có kết nối/model lỗi). **PASS** (toàn bộ, không có test nào sai lệch so với hành vi không-stream cũ).

## T008 — Unit test FE `useChat.ts` streaming (`app/ui/src/composables/useChat.spec.ts`)

- Toàn bộ 12 test hiện có của `useChat` (user/assistant message, lỗi IPC, markdown intent, fileID, processingSteps, phân loại lỗi X-02, retry) vẫn **PASS** không đổi hành vi.
- `nối dần nội dung từ chat:stream-chunk rồi chốt bằng kết quả SendMessage (R-04)`: giả lập 2 chunk `chat:stream-chunk` trong lúc `SendMessage` đang "chạy" (mock), expected nội dung bong bóng tạm nối dần thành `"chào bạn"` trước khi `SendMessage` resolve, sau khi resolve message cuối cùng khớp đúng `reply.message`. **PASS**
- `bỏ qua chunk không đang chờ sau khi SendMessage đã resolve (R-04)`: phát 1 chunk sau khi đã resolve xong → không làm thay đổi message đã chốt. **PASS**

## T009 — Chạy test tổng hợp

- `go test ./...` (`app/core`, build tạm `frontend/dist/.gitkeep` để qua lỗi embed pre-existing không liên quan tới R-04): tất cả package `ok`, không có `FAIL`. Log: `evidence/go-test.log`.
- `npx vitest run` (`app/ui`): `110 passed, 1 failed` — 1 test fail (`HoiDapView.spec.ts > hiện panel "Chỉ số nổi bật" khi bấm link trong câu trả lời`) là lỗi **pre-existing, không liên quan tới R-04** (đã xác nhận bằng `git stash` tạm toàn bộ thay đổi R-04 rồi chạy lại cùng file test — vẫn fail y hệt). Log: `evidence/vitest.log`.
- `npx vue-tsc --noEmit` (`app/ui`): không có lỗi type. Không ghi log riêng vì output rỗng.
- `xvfb-run wails dev`/`wails build`: **không chạy được** — CLI `wails` chưa cài trong môi trường container của phiên này (`which wails` không tìm thấy). Đã xác minh thay thế bằng `go build ./pkg/... ./internal/...` + `go build .` (core, cần tạo tạm `frontend/dist/.gitkeep` vì thư mục build FE không tồn tại — hạn chế môi trường có sẵn từ trước, không phải do R-04) và `npx vue-tsc --noEmit` + `npx vitest run` (ui) để xác nhận code biên dịch/qua test.

## Kiểm thử thủ công qua `agent-browser`

Không áp dụng cho hạng mục này: thay đổi của R-04 không thêm component UI mới hay thay đổi cấu trúc DOM/CSS của bong bóng chat (chỉ thay đổi cách nội dung được nối dần vào state `messages` hiện có qua composable `useChat.ts`) — không có giao diện mới cần chụp ảnh trực quan để xác nhận. Hành vi hiển thị dần được xác nhận qua test tự động ở mục T008 (mô phỏng chuỗi event `chat:stream-chunk`). Không cần `agent-browser`/chụp ảnh `result.png` cho hạng mục này.
