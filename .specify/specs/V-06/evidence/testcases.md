# Test case — V-06: Chỉ báo file kết quả từ BE thay heuristic ở FE

## T005 — `extractGeneratedFile` (BE unit test)

- **Test**: `TestExtractGeneratedFile` (5 case con)
  - Có chỉ báo hợp lệ, tên file đã có đuôi `.md` → tách đúng clean content + tên file
  - Chỉ báo hợp lệ, tên file thiếu đuôi `.md` → tự thêm `.md`
  - Không có chỉ báo → `ok=false`, nội dung giữ nguyên
  - Chỉ báo thiếu tên file (`<!--sora-file:-->`) → `ok=false`
  - Chỉ báo nằm giữa chừng nội dung (không phải cuối cùng) → `ok=false`, không bị cắt nhầm
- **Pass/Fail**: PASS (cả 5 case con)

## T006 — `system_prompt` rỗng vẫn chèn chỉ báo nội bộ

- **Test**: `TestSendMessageInsertsSystemPrompt` — `system_prompt` tuỳ chỉnh vẫn là system message **đầu tiên**, `fileMarkerInstruction` là message thứ hai (không ghi đè giá trị người dùng)
- **Test**: `TestSendMessageEmptySystemPromptStillInsertsFileMarkerInstruction` (đổi tên từ `TestSendMessageEmptySystemPromptNotInserted`) — `system_prompt` rỗng vẫn có đúng 1 system message là `fileMarkerInstruction`, không phải "không có system message nào" như hành vi cũ
- **Pass/Fail**: PASS (cả hai)

## T007 — Tích hợp `SendMessage` với/không có chỉ báo

- **Test**: `TestSendMessageWithGeneratedFileMarker` — response LLM có `<!--sora-file:tom-tat.md-->` ở cuối → `ChatReply.GeneratedFile.Name == "tom-tat.md"`, `Message.Content` đã lưu (cả trong reply lẫn trong lịch sử DB) không còn chứa chỉ báo
- **Test**: `TestSendMessageWithoutGeneratedFileMarker` — response LLM bình thường → `GeneratedFile` nil, nội dung giữ nguyên 100%
- **Pass/Fail**: PASS (cả hai)

## T010 — FE: hiện chip theo `generatedFile` từ BE, không còn đoán theo từ khoá câu hỏi

- **Test**: `BE báo generatedFile (bất kể câu hỏi diễn đạt thế nào) → hiện nút Tải file .md, tải đúng nội dung gốc với đúng tên file (V-06)` — câu hỏi không chứa từ khoá `.md`/`markdown` nào, vẫn hiện đúng chip + tải đúng tên file BE báo
- **Test**: `câu trả lời AI có câu dẫn chat trước dòng gạch ngang → tải file bỏ phần dẫn, chỉ giữ nội dung thật (V-04/V-06)` — PASS
- **Test**: `BE báo generatedFile → bong bóng chỉ hiện file chip, bấm chip mở panel đúng nội dung đã bỏ câu dẫn (V-05/V-06)` — PASS
- **Test**: `BE không báo generatedFile → dù trả lời có cú pháp markdown vẫn render inline, không hiện file chip (V-06)` — câu trả lời có `**in đậm**`/danh sách nhưng BE không gắn `generatedFile` → vẫn render inline, đúng tiêu chí SC-002
- **Pass/Fail**: PASS (cả 4), cùng 32 test cũ khác trong file không hồi quy (36/36 pass)

## T011 — Build & test tổng hợp

```
# go build ./... (app/core) — pass, không lỗi
# go test ./... (app/core)
ok  	sora-agent-studio/core
ok  	sora-agent-studio/core/cmd/sign-release
ok  	sora-agent-studio/core/internal/analysis
ok  	sora-agent-studio/core/internal/connections
ok  	sora-agent-studio/core/internal/converter
ok  	sora-agent-studio/core/internal/crypto
ok  	sora-agent-studio/core/internal/database
ok  	sora-agent-studio/core/internal/embedding
ok  	sora-agent-studio/core/internal/files
ok  	sora-agent-studio/core/internal/history
ok  	sora-agent-studio/core/internal/llm
ok  	sora-agent-studio/core/internal/parser
ok  	sora-agent-studio/core/internal/settings
ok  	sora-agent-studio/core/internal/tray
ok  	sora-agent-studio/core/internal/update
ok  	sora-agent-studio/core/internal/webcrawl

# npx vue-tsc --noEmit (app/ui) — pass, không lỗi

# npx vitest run (app/ui)
 Test Files  29 passed (29)
      Tests  152 passed (152)

# npx eslint . (app/ui) — 0 error, 2 warning v-html (đã có từ trước, không liên quan V-06)
```

Ghi chú: `golangci-lint` không có sẵn trong môi trường này (`command not found`) — đã bù bằng `go build`/`go vet`/`go test` đầy đủ, không phát hiện lỗi.

## Bổ sung sau review: gộp 2 system message thành 1

Phát hiện khi test thật với LM Studio (model `google/gemma-4-e2b`): request JSON gửi đúng 2 message `role: system` (system_prompt tuỳ chỉnh + `fileMarkerInstruction`) như thiết kế ban đầu, nhưng model không tuân theo chỉ báo — không emit `<!--sora-file:...-->`. Nguyên nhân nghi ngờ: chat template của một số model (Gemma...) chỉ xử lý đúng 1 message `system`, bỏ qua hoặc gộp sai khi có từ 2 trở lên.

- Sửa: gộp `system_prompt` (nếu có) + `fileMarkerInstruction` thành **đúng 1** system message (`systemPrompt + "\n\n" + fileMarkerInstruction`), không còn tách riêng 2 message.
- Cập nhật `TestSendMessageInsertsSystemPrompt` (assert nội dung gộp, không còn message system thứ hai), `TestSendMessageEmptySystemPromptStillInsertsFileMarkerInstruction` (không đổi, vẫn đúng 1 message), `TestSendMessageTrimsHistoryOverTokenBudget` (chỉ assert role, không assert nội dung chính xác vì đã gộp thêm fileMarkerInstruction).
- `go test ./...` pass lại toàn bộ sau sửa.
