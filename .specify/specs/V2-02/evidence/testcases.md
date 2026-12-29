# Test case — V2-02: LLM trả JSON block thay marker text

## T006 — `app_test.go` (BE)

- `TestSendMessageWithGeneratedFileMarker`: response LLM dùng chỉ báo marker cũ (V-06) → `GeneratedFile.Name` đúng, `Message.Content` không lẫn cú pháp kỹ thuật, nội dung lưu DB là JSON block (`"type":"file"`, `"filename":"tom-tat.md"`), `App.GetConversation` tách lại đúng `Content`/`GeneratedFile`. PASS (cập nhật từ assertion cũ, đổi theo cách lưu mới)
- `TestSendMessageWithoutGeneratedFileMarker`: response bình thường (không file) → `GeneratedFile` nil, `Content` giữ nguyên. PASS (không đổi)
- `TestSendMessageWithJSONBlockReply` (mới): response LLM đúng định dạng JSON mảng block mới → `GeneratedFile.Name`, `Message.Content` (chỉ phần text), `ChatReply.Blocks` (2 block) đều đúng. PASS
- `TestSendMessageWithMalformedJSONWhenFileExpected` (mới): response LLM là JSON hỏng (model không tuân theo hướng dẫn) khi lẽ ra phải tạo file → fallback đúng 1 block text nguyên văn, `GeneratedFile` nil, không lỗi/crash. PASS
- `TestSendMessageInsertsSystemPrompt`/`TestSendMessageEmptySystemPromptStillInsertsFileMarkerInstruction`: không đổi logic, vẫn PASS (chỉ đổi nội dung `fileMarkerInstruction` sang yêu cầu JSON, không đổi cấu trúc 1 system message).
- Đã xoá `TestExtractGeneratedFile` cùng với hàm `extractGeneratedFile`/`fileMarkerRe` (thay bằng `history.ParseMessageContent`, đã có test riêng ở `internal/history/content_test.go` từ V2-01).

## T007 — Build & test tổng hợp

```
# go build ./... (app/core) — pass
# go test ./... (app/core) — toàn bộ package pass, gồm TestSendMessage*, TestGetConversation*
ok  	sora-agent-studio/core
ok  	sora-agent-studio/core/internal/history
... (14 package khác đều ok)

# npx vue-tsc --noEmit (app/ui) — pass, không lỗi type sau khi thêm MessageBlock/blocks vào types.ts
```

Ghi chú: `golangci-lint` không có sẵn trong môi trường này — bù bằng `go build`/`go vet` (qua `go test`) đầy đủ. Chưa đổi FE hiển thị (`HoiDapView.vue` vẫn đọc `content`/`generatedFile` như cũ) — đúng phạm vi ngoài của spec, sẽ làm ở `V2-03`.

## Cập nhật sau review: luôn yêu cầu JSON (kể cả câu trả lời thường)

Theo yêu cầu người dùng: `fileMarkerInstruction` ban đầu chỉ yêu cầu JSON khi cố ý tạo file (giữ nguyên trả lời text bình thường cho câu hỏi khác) — đổi lại thành **luôn** yêu cầu AI trả lời bằng JSON mảng block cho mọi câu trả lời (1 phần tử "text" tối thiểu; thêm "file" khi cần). `go build`/`go test ./...` (app/core) vẫn pass không đổi — logic `ParseMessageContent` không đổi, vẫn fallback đúng khi model không tuân theo (test mock trả plain text vẫn qua do rơi vào nhánh fallback 1 block text).
