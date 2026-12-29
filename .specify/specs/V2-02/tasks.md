# Tasks: V2-02 — LLM trả JSON block thay marker text

- [X] T001 `app/core/pkg/types/types.go`: thêm `MessageBlock{Type, Content, FileName}`, hằng `BlockTypeText`/`BlockTypeFile`, `ChatReply.Blocks []MessageBlock` (omitempty)
- [X] T002 `app/ui/src/shared/types.ts`: mirror `MessageBlock`, hằng loại block, `ChatReply.blocks`
- [X] T003 `app/core/internal/history/content.go`: xoá `MessageBlock`/hằng cục bộ, dùng `types.MessageBlock` (import `pkg/types`); sửa `internal/history/content_test.go` theo type mới nếu cần
- [X] T004 `app/core/app.go`: đổi `fileMarkerInstruction` sang yêu cầu JSON mảng block; xoá `fileMarkerRe`/`extractGeneratedFile`; `SendMessage` dùng `history.ParseMessageContent`/`SerializeMessageContent` để parse/lưu/tính `clean`/`GeneratedFile`/`Blocks`
- [X] T005 `app/core/app.go` (`App.GetConversation`): đổi sang `history.ParseMessageContent(m.Content)` thay `extractGeneratedFile`
- [X] T006 [P] `app/core/app_test.go`: cập nhật assertion DB content của test V-06 cũ (giờ là JSON block, không còn chuỗi "sora-file" thô); thêm test AI trả JSON block hợp lệ (Blocks/GeneratedFile/Content đúng) và AI trả JSON sai định dạng khi lẽ ra tạo file (fallback 1 block text, không lỗi)
- [X] T007 Chạy `go build ./...` + `go test ./...` (app/core), `vue-tsc --noEmit` (app/ui), chụp bằng chứng vào `.specify/specs/V2-02/evidence/testcases.md`
