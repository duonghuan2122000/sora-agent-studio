# Danh sách Task: Streaming câu trả lời AI

**Mã PBI**: R-04
**Nguồn**: plan.md, spec.md, research.md, data-model.md, contracts/events.md, quickstart.md

## Pha 1: Setup

- [X] T001 Thêm hằng số event `ChatStreamChunk`, `ChatStreamDone` vào `app/core/pkg/events/events.go` và `CHAT_STREAM_CHUNK`, `CHAT_STREAM_DONE` vào `app/ui/src/shared/events.ts` (cùng giá trị chuỗi `chat:stream-chunk`/`chat:stream-done`, theo contracts/events.md)
- [X] T002 [P] Thêm struct `ChatStreamChunkEvent{ConversationID int64, Delta string}` và `ChatStreamDoneEvent{ConversationID int64, Reply ChatReply}` vào `app/core/pkg/types/types.go`, kèm interface tương ứng `ChatStreamChunkEvent`/`ChatStreamDoneEvent` vào `app/ui/src/shared/types.ts` (theo data-model.md)

## Pha 2: Foundational

- [X] T003 Thêm hàm `ChatStream(conn types.ModelConnection, messages []ChatMessage, onChunk func(delta string)) (ChatResult, error)` tại `app/core/internal/llm/llm.go`: gửi request với `stream: true`, đọc response theo dòng (`bufio.Scanner`), bỏ qua dòng rỗng, nhận diện tiền tố `data: `, dừng khi gặp `data: [DONE]`, parse mỗi chunk JSON lấy `choices[0].delta.content`, gọi `onChunk` cho delta không rỗng, cộng dồn thành `Content` cuối, giữ `UsageTokens` nếu response có `usage` ở chunk cuối. Giữ nguyên hàm `Chat` hiện có (không xoá, không đổi hành vi).
- [X] T004 [P] Unit test `ChatStream` tại `app/core/internal/llm/llm_test.go`: dựng `httptest.Server` trả về chuỗi SSE giả lập nhiều `data:` chunk + `data: [DONE]`, xác nhận `onChunk` được gọi đúng số lần/đúng nội dung từng delta, `Content` cuối cùng đúng là nối toàn bộ delta, và trường hợp response lỗi/JSON hỏng trả về error.

## Pha 3: User Story 1 - Câu trả lời hiện dần khi hỏi đáp tự do (Ưu tiên: P1)

**Mục tiêu**: Người dùng hỏi 1 câu → câu trả lời hiện dần theo từng đoạn trong lúc model sinh; sau khi xong, lịch sử DB và context-usage đúng như luồng không-stream cũ.
**Tiêu chí kiểm thử độc lập**: chạy `xvfb-run wails dev`, hỏi 1 câu, quan sát theo `quickstart.md` bước 3–6; `go test ./...` và `vitest run` pass.

- [X] T005 [US1] Sửa `App.SendMessage` tại `app/core/app.go`: thay lời gọi `llm.Chat(conn, chatHistory)` bằng `llm.ChatStream(conn, chatHistory, onChunk)`, trong đó `onChunk` gọi `runtime.EventsEmit(a.ctx, events.ChatStreamChunk, types.ChatStreamChunkEvent{ConversationID: userMsg.ConversationID, Delta: delta})` (bỏ qua nếu `a.ctx == nil`, cùng pattern `emitProcessingStep`). Sau khi lưu `assistantMsg` và tính `used`, trước khi `return`, emit `events.ChatStreamDone` với `types.ChatStreamDoneEvent{ConversationID: userMsg.ConversationID, Reply: types.ChatReply{...}}` (cùng giá trị sẽ trả về). Không đổi signature `SendMessage`, không đổi hành vi lưu DB/tính context-usage.
- [X] T006 [P] [US1] Unit test tại `app/core/app_test.go`: `SendMessage` với mock/stub `llm.ChatStream` (hoặc httptest SSE server) giả lập nhiều chunk → xác nhận message lưu DB và `ContextUsage` trả về giống hệt kết quả khi dùng `llm.Chat` không-stream (so sánh với test cũ của M-08/X-01); nếu có `a.ctx`, xác nhận có phát `ChatStreamChunk` đúng số lần và đúng 1 `ChatStreamDone` cuối cùng khớp giá trị trả về.
- [X] T007 [US1] Sửa composable `useChat.ts` tại `app/ui/src/composables/useChat.ts` (hàm `doSend`): trước khi gọi IPC `SendMessage`, thêm vào `messages` một message assistant tạm (nội dung rỗng, id tạm âm hoặc cờ `pending`); đăng ký `EventsOn(CHAT_STREAM_CHUNK, handler)` nối `delta` vào content message tạm đó khi `conversationId` khớp phiên đang chờ; khi `await SendMessage(...)` resolve thành công, hủy đăng ký event, thay message tạm bằng `reply.message` thật và cập nhật state `contextUsage`; khi lỗi, hủy đăng ký event rồi xử lý qua `classifyChatError`/`retry()` như hiện tại (xoá hoặc đánh dấu lỗi message tạm theo đúng hành vi cũ của message assistant khi lỗi).
- [X] T008 [P] [US1] Unit test tại `app/ui/src/composables/useChat.spec.ts` (hoặc file test tương ứng đã có): mock wailsjs runtime `EventsOn`/`EventsOff` và mock IPC `SendMessage`, giả lập phát vài `CHAT_STREAM_CHUNK` trước khi `SendMessage` resolve, xác nhận nội dung message tạm được nối dần đúng thứ tự, sau khi resolve message cuối cùng khớp `reply.message`/`contextUsage`, và trường hợp `SendMessage` reject vẫn gọi đúng `classifyChatError` như test hiện có.
- [X] T009 [US1] Chạy `cd app/core && go test ./... 2>&1 | tail -40` và `cd app/ui && npx vitest run 2>&1 | tail -60`, lưu log tóm tắt vào `.specify/specs/R-04/evidence/go-test.log` và `.specify/specs/R-04/evidence/vitest.log`; nếu môi trường cho phép, chạy thử `xvfb-run wails dev` build frontend (`vue-tsc --noEmit`) và ghi kết quả vào `.specify/specs/R-04/evidence/wails-build.log`.

## Pha cuối: Polish & Cross-cutting

- [X] T010 Rà soát lại `app/core/internal/llm/llm.go`: xác nhận hàm `Chat` (non-stream) không còn nơi nào gọi tới nữa nếu không cần giữ — nếu không còn caller nào khác ngoài test cũ, cân nhắc giữ nguyên để không phá test cũ hiện có, chỉ cập nhật comment đầu file nếu mô tả "Không streaming" không còn đúng.
- [X] T011 Cập nhật comment/docstring liên quan ở `app/core/pkg/events/events.go`, `app/ui/src/shared/events.ts`, `app/core/app.go` (docstring hàm `SendMessage`) cho khớp hành vi mới (đã streaming), theo đúng văn phong tiếng Việt hiện có trong file.

## Sơ đồ phụ thuộc

Setup (T001–T002) → Foundational (T003–T004) → User Story 1 (T005–T009, tuần tự theo thứ tự liệt kê vì cùng chạm `app.go`/`useChat.ts` lần lượt BE rồi FE) → Polish (T010–T011).
Chỉ có một user story (P1) — không có story khác phụ thuộc chéo.

## Ví dụ chạy song song

- T002 có thể làm song song với T001 (file khác: `types.go`/`types.ts` so với `events.go`/`events.ts`).
- T004 (test `llm_test.go`) có thể viết song song với T003 đang hoàn thiện nếu dùng TDD, nhưng cần `ChatStream` tồn tại để test biên dịch — khuyến nghị làm tuần tự T003 → T004 để tránh test treo.
- T006 và T008 là test của hai làn khác nhau (BE/FE), có thể làm song song với nhau sau khi T005/T007 tương ứng xong.

## Chiến lược triển khai

- MVP đề xuất: toàn bộ User Story 1 (đây là story duy nhất của hạng mục, đúng tiêu chí xong trong lo-trinh.md).
- Thứ tự giao hàng: Setup → Foundational (hợp đồng event + hàm `ChatStream`) → BE tích hợp vào `SendMessage` (T005–T006) → FE hiển thị dần (T007–T008) → kiểm thử tổng hợp + bằng chứng (T009) → polish (T010–T011).
- Nếu BE (T001–T006) hoàn tất nhưng FE (T007–T008) vượt quá tổng 4 giờ của cả hạng mục, đây là điểm tách hợp lý nhất thành `R-04a` (đã xong: hợp đồng event + BE emit đúng) / `R-04b` (FE render dần) theo đúng gợi ý trong spec.md/lo-trinh.md.
