# Danh sách Task: Hỏi đáp theo file đã nạp (ngữ cảnh thật + các bước xử lý thật)

**Mã PBI**: A-05
**Nguồn**: plan.md, spec.md

## Pha 1: Setup

- [X] T001 Thêm hằng số event `ChatProcessingStep = "chat:processing-step"` vào `app/core/pkg/events/events.go` và `CHAT_PROCESSING_STEP` (cùng giá trị chuỗi) vào `app/ui/src/shared/events.ts`.
- [X] T002 Thêm type `ProcessingStepEvent` (`Step string`/`step`, `Status string`/`status`) vào `app/core/pkg/types/types.go` và `app/ui/src/shared/types.ts` (giữ tên field khớp `ProcessingStep`/`ProcessingStepStatus` đã có ở `app/ui/src/components/ProcessingSteps.vue`).

## Pha 2: Foundational

- [X] T003 Thêm `HasChunks(fileID int64) (bool, error)` vào `app/core/internal/embedding/embedding.go` (đếm `chunks` theo `file_id`, trả `true` nếu > 0).
- [X] T004 [P] Thêm test `TestHasChunks` trong `app/core/internal/embedding/embedding_test.go`: chưa có chunk → `false`; sau `SaveChunks` → `true`.

## Pha 3: User Story 1 — Trả lời đúng ngữ cảnh file + hiện bước xử lý thật (Ưu tiên: P1)

**Mục tiêu**: câu hỏi kèm file làm ngữ cảnh trả lời đúng nội dung file (nhánh nhỏ dùng A-01, nhánh lớn dùng A-02–A-04), khối "các bước xử lý" hiện đúng tiến trình thật; không chọn file vẫn chat tự do như cũ.
**Tiêu chí kiểm thử độc lập**: chạy `go test ./app/core/...` qua các test ở T006/T007/T008 và `vitest run` qua test ở T013/T014 mà không cần UI thật.

- [X] T005 [US1] Đổi chữ ký `App.SendMessage` trong `app/core/app.go` thành `SendMessage(conversationID int64, content string, fileID int64) (types.ChatReply, error)`; khi `fileID == 0` giữ nguyên toàn bộ logic hiện có (system_prompt/trim history/ContextUsage), không emit event.
- [X] T006 [US1] Trong `app/core/app.go::SendMessage`, khi `fileID != 0`: gọi `a.GetOrConvert(fileID)` lấy nội dung `.md`, emit `events.ChatProcessingStep` bước `"Đọc nội dung file"` (doing rồi done); nếu lỗi/nội dung rỗng, trả lỗi ngay, không gọi LLM với ngữ cảnh rỗng.
- [X] T007 [US1] Trong `app/core/app.go::SendMessage`, nhánh file nhỏ (`analysis.IsSmallFile(mdContent, 0)` true): ghép `analysis.BuildReferenceBlock(rec.Name, "", mdContent)` thành 1 message ngữ cảnh (role `user`, thêm trước câu hỏi hiện tại trong `chatHistory`, không tính vào `trimHistoryToTokenBudget`); không emit bước "Tìm đoạn liên quan".
- [X] T008 [US1] Trong `app/core/app.go::SendMessage`, nhánh file lớn (`IsSmallFile` false): emit bước `"Tìm đoạn liên quan"` (doing) → nếu `embedding.HasChunks(fileID)` false, chunk bằng `analysis.ChunkMarkdown(mdContent)` rồi `embedding.SaveChunks` + `embedding.GenerateAndSave(conn, conn.DefaultModelID, ...)` cho toàn bộ chunk vừa lưu; sau đó `embedding.FetchEmbeddings(conn, conn.DefaultModelID, []string{câu hỏi})` lấy vector câu hỏi, `embedding.TopKChunks(fileID, queryVector, k)` (k=3, hằng số cục bộ) lấy top chunk, ghép từng chunk qua `analysis.BuildReferenceBlock(rec.Name, chunk.Heading, chunk.Content)` thành các message ngữ cảnh; emit bước "Tìm đoạn liên quan" done. Lỗi ở bất kỳ bước con nào → trả lỗi rõ ràng, không rơi về trả lời không ngữ cảnh.
- [X] T009 [US1] Trong `app/core/app.go::SendMessage`, sau khi gọi `llm.Chat` thành công, emit bước `"Soạn câu trả lời"` done (emit doing ngay trước lúc gọi `llm.Chat`); vẫn giữ nguyên phần tính `used`/`ContextUsage` hiện có.
- [X] T010 [US1] Grep toàn repo `SendMessage(` và sửa mọi lời gọi còn thiếu tham số `fileID` (ít nhất `app/core/app_test.go`, `app/ui/src/composables/useChat.ts`) để khớp chữ ký mới.
- [X] T011 [US1] Thêm test trong `app/core/app_test.go`: `TestSendMessageWithSmallFileUsesDirectContext` (fileID trỏ tới file nhỏ, assert request gửi `llm.Chat` chứa nội dung file qua `BuildReferenceBlock`) và `TestSendMessageWithoutFileKeepsPlainChat` (fileID=0, hành vi như cũ, không emit event).
- [X] T012 [US1] Thêm test trong `app/core/app_test.go`: `TestSendMessageWithLargeFileUsesTopKChunks` (fileID trỏ file lớn giả lập qua mock embedding/connections, assert chỉ gửi top-k chunk, không gửi toàn bộ nội dung) và `TestSendMessageReusesExistingChunks` (gọi `SendMessage` 2 lần với cùng fileID lớn, assert `GenerateAndSave`/chunk chỉ chạy ở lần đầu — qua đếm số lần gọi FetchEmbeddings cho toàn file).
- [X] T013 [US1] Sửa tay `app/ui/wailsjs/go/main/App.d.ts` và `App.js`: `SendMessage` thêm tham số `fileID: number`.
- [X] T014 [US1] Sửa `app/ui/src/composables/useChat.ts`: `send(content, fileID = 0)` truyền `fileID` vào `SendMessage`; thêm `processingSteps = ref<ProcessingStep[]>([])`, lắng nghe `EventsOn(CHAT_PROCESSING_STEP, ...)` (import từ `wailsjs/runtime`) khi `sending=true`, reset mảng khi bắt đầu `send` mới và khi `sending` chuyển về false; export `processingSteps`.
- [X] T015 [US1] Chuyển `ProcessingStep`/`ProcessingStepStatus` từ khai báo cục bộ trong `app/ui/src/components/ProcessingSteps.vue` sang `app/ui/src/shared/types.ts`, import lại trong component (không đổi hành vi hiển thị).
- [X] T016 [US1] Sửa `app/ui/src/views/HoiDapView.vue`: thêm UI chọn 1 file trong phiên (`useSessionFiles`) làm ngữ cảnh cho câu hỏi tiếp theo (mặc định không chọn file nào = chat tự do); render `<ProcessingSteps :steps="processingSteps" />` phía trên vùng đang chờ trả lời khi `sending` và `processingSteps.length > 0`; truyền `fileID` đã chọn vào `send()`.
- [X] T017 [P] [US1] Thêm test trong `app/ui/src/composables/useChat.spec.ts` (tạo mới nếu chưa có): gọi `send` với `fileID` truyền đúng tham số cho `SendMessage` mock; `processingSteps` cập nhật đúng khi mock `EventsOn` bắn event.
- [X] T018 [P] [US1] Thêm/sửa test trong `app/ui/src/views/HoiDapView.spec.ts`: chọn file rồi gửi câu hỏi → `SendMessage` mock nhận đúng `fileID`; không chọn file → `fileID` là 0/không hiện `ProcessingSteps`.

## Pha cuối: Polish & Cross-cutting

- [X] T019 Chạy `go build ./... `, `go vet ./...`, `golangci-lint run`, `go test ./...` (toàn bộ, không chỉ gói sửa) — log vào `.specify/specs/A-05/evidence/go-test.txt`.
- [X] T020 Chạy `vue-tsc --noEmit`, `eslint .`, `vitest run` — log vào `.specify/specs/A-05/evidence/vitest.txt`; chụp/ghi lại 1 ảnh hoặc đoạn log minh hoạ khối "các bước xử lý" hiện bước thật làm bằng chứng tại `.specify/specs/A-05/evidence/`.
- [X] T021 Cập nhật đoạn doc-comment của `App.SendMessage` trong `app/core/app.go` để mô tả đầy đủ hành vi mới (nhánh file nhỏ/lớn, emit event) kế tiếp các ghi chú M-09/X-01/M-10 đã có.

## Sơ đồ phụ thuộc

Pha 1 → Pha 2 → Pha 3 (User Story 1, tuần tự T005→T009 vì cùng sửa 1 hàm; T010 sau T005; T011/T012 sau T009; T013 độc lập có thể làm song song với T005-T009; T014 cần T001/T002/T013; T015 độc lập; T016 cần T014/T015; T017/T018 cần T014/T016) → Pha cuối (cần toàn bộ Pha 3 xong).

Không có User Story 2 — toàn bộ hạng mục là một lát cắt (P1) duy nhất theo spec.md.

## Chiến lược triển khai

- MVP = toàn bộ User Story 1 (hạng mục không chia nhỏ được nữa, nằm trong ngân sách 3 giờ của dòng lộ trình A-05).
- Thứ tự thực hiện: Setup → Foundational (HasChunks) → BE (T005-T012) → FE (T013-T018) → Polish (T019-T021).
