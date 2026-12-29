# Tasks: V-06 — Chỉ báo file kết quả từ BE thay heuristic ở FE

- [X] T001 BE: thêm `GeneratedFile{Name string}` + field `ChatReply.GeneratedFile *GeneratedFile \`json:"generatedFile,omitempty"\`` trong `app/core/pkg/types/types.go`
- [X] T002 FE: mirror `GeneratedFile`/`ChatReply.generatedFile` trong `app/ui/src/shared/types.ts`
- [X] T003 BE: thêm hằng `fileMarkerInstruction`, biến `fileMarkerRe`, hàm `extractGeneratedFile(content string) (clean string, fileName string, ok bool)` trong `app/core/app.go`
- [X] T004 BE: sửa `SendMessage` — luôn append `fileMarkerInstruction` làm system message thứ 2 (sau system prompt tuỳ chỉnh nếu có); gọi `extractGeneratedFile(result.Content)`, lưu `clean` qua `SaveMessage`, gắn `GeneratedFile` vào `ChatReply`; dùng `clean` khi ước lượng token thay `result.Content`
- [X] T005 BE test: unit test `extractGeneratedFile` (có chỉ báo hợp lệ, không có chỉ báo, chỉ báo sai định dạng/thiếu tên file, chỉ báo giữa chừng nội dung không tính) trong `app/core/app_test.go`
- [X] T006 BE test: sửa `TestSendMessageEmptySystemPromptNotInserted` → đổi tên + assert vẫn có đúng 1 system message (chỉ báo nội bộ) dù `system_prompt` rỗng, nội dung khác system prompt tuỳ chỉnh
- [X] T007 BE test: thêm test tích hợp `SendMessage` — response LLM có chỉ báo → `ChatReply.GeneratedFile` đúng tên, `Message.Content` không còn chỉ báo; response không có chỉ báo → `GeneratedFile` nil, nội dung giữ nguyên
- [X] T008 FE: `ChatMessage.generatedFile?: { name: string }` trong `app/ui/src/composables/useChat.ts`, gắn từ `reply.generatedFile ?? undefined`
- [X] T009 FE: xoá `wantsMarkdownFile`/`precedingUserWantsMarkdownFile`/`WANTS_MARKDOWN_FILE_RE` trong `HoiDapView.vue`; đổi điều kiện hiện chip nhánh AI tự sinh sang `m.generatedFile`; chip dùng tên `m.generatedFile.name`; `filePanelTitle()`/`filePanelContent()`/`downloadMarkdownContent()` đọc theo `m.generatedFile` khi có
- [X] T010 FE test: sửa mock `SendMessage` trong `HoiDapView.spec.ts` để trả `generatedFile` khi cần; sửa các test V-04/V-05 trước đó dựa theo từ khoá câu hỏi sang mock `generatedFile` trực tiếp; thêm test "câu hỏi diễn đạt khác không chứa markdown/.md nhưng AI xác nhận tạo file (có generatedFile) → vẫn hiện chip"; thêm test "AI trả lời có cú pháp markdown nhưng không có generatedFile → không hiện chip"
- [X] T011 Build/test: `go test ./...` pass; `vue-tsc --noEmit` pass; `vitest run` 29 file/152 test pass — log trong `.specify/specs/V-06/evidence/testcases.md`
