# Kế hoạch triển khai: V-06 — Chỉ báo file kết quả từ BE thay heuristic ở FE

**Mã PBI**: V-06 | Spec: [spec.md](spec.md)

## Quyết định kỹ thuật chính

- **Định dạng chỉ báo**: 1 dòng cố định ở cuối câu trả lời, dạng comment HTML:
  `<!--sora-file:ten-file.md-->`. Chọn comment HTML (không phải JSON) vì: (1) không hiện ra khi
  render markdown — trình render markdown/HTML sanitizer vốn đã bỏ comment; (2) LLM dễ tuân thủ
  đúng cú pháp hơn JSON lồng trong text; (3) regex nhận diện đơn giản, không cần parse JSON.
- **Hướng dẫn AI luôn được chèn, độc lập với `system_prompt` tuỳ chỉnh (S-06)**: thêm 1 hằng số
  `fileMarkerInstruction` trong `app.go`, luôn append làm **system message thứ hai** (sau system
  message tuỳ chỉnh của người dùng nếu có) — không gộp vào nội dung `system_prompt` để không phá
  vỡ giá trị người dùng tự lưu, và vẫn hoạt động cả khi `system_prompt` rỗng.
- **BE tách chỉ báo khỏi nội dung trước khi lưu**: hàm `extractGeneratedFile(content string) (clean string, fileName string, ok bool)` dùng regex `(?s)\n*<!--sora-file:([^\n>]+)-->\s*$` khớp đúng cuối chuỗi; nội dung đã lưu vào DB (`SaveMessage`) và trả về FE đều là `clean` (không chứa chỉ báo) — tự động thoả FR-005 vì chỉ báo không bao giờ tới được tầng hiển thị.
- **Hợp đồng IPC mới**: thêm `GeneratedFile{Name string}` vào `pkg/types/types.go`, field `GeneratedFile *GeneratedFile` (`omitempty`) trong `ChatReply`; mirror `shared/types.ts`.
- **FE bỏ heuristic**: xoá `wantsMarkdownFile`/`precedingUserWantsMarkdownFile`/`WANTS_MARKDOWN_FILE_RE` khỏi `HoiDapView.vue`; `useChat.ts` gắn `generatedFile: reply.generatedFile ?? undefined` vào `ChatMessage` (giống `crawledPage`); điều kiện hiện chip đổi thành `m.generatedFile` (thay `precedingUserWantsMarkdownFile(i)`); chip dùng tên từ `m.generatedFile.name`; `filePanelTitle()`/`filePanelContent()` và `downloadMarkdownContent()` đọc tên/nội dung theo `m.generatedFile` khi có.

## File sẽ thêm/sửa

- `app/core/pkg/types/types.go`: thêm `GeneratedFile`, field `ChatReply.GeneratedFile`.
- `app/ui/src/shared/types.ts`: mirror `GeneratedFile`, field `ChatReply.generatedFile`.
- `app/core/app.go`: hằng `fileMarkerInstruction`, biến `fileMarkerRe`, hàm `extractGeneratedFile`; sửa `SendMessage` — luôn thêm system message thứ 2, tách chỉ báo trước khi `SaveMessage`, gắn `GeneratedFile` vào `ChatReply`, dùng `clean` cho ước lượng token thay vì `result.Content`.
- `app/core/app_test.go`: sửa `TestSendMessageEmptySystemPromptNotInserted` (giờ vẫn có 1 system message — chỉ báo nội bộ — dù `system_prompt` rỗng); thêm test `extractGeneratedFile` (unit) và test tích hợp `SendMessage` với response có/không có chỉ báo.
- `app/ui/src/composables/useChat.ts`: `ChatMessage.generatedFile?: { name: string }`, gắn từ `reply.generatedFile`.
- `app/ui/src/views/HoiDapView.vue`: xoá heuristic cũ, đổi điều kiện hiện chip + `filePanelTitle()`/`filePanelContent()`/`downloadMarkdownContent()` sang đọc `m.generatedFile`.
- `app/ui/src/views/HoiDapView.spec.ts`: sửa mock `SendMessage` để trả `generatedFile` khi cần; cập nhật/thêm test theo kịch bản chấp nhận của spec (nhiều cách diễn đạt, không hiện nhầm khi không có chỉ báo).

## Điểm rủi ro / ràng buộc liên quan

- `TestSendMessageInsertsSystemPrompt`/`TestSendMessageEmptySystemPromptNotInserted` (S-06) kiểm
  tra số lượng và nội dung system message gửi lên LLM — phải cập nhật đúng 1 test (tên đổi phản
  ánh hành vi mới), không được làm hỏng hành vi `system_prompt` tuỳ chỉnh của người dùng (vẫn là
  system message **đầu tiên**, giữ nguyên nội dung gốc).
- Không đổi luồng `markdownFile` (D-05)/`crawledPage` (K-06) — chỉ đổi nhánh AI tự sinh.
- `result.UsageTokens`/ước lượng token: đổi sang dùng `clean` (nội dung đã lưu) thay vì
  `result.Content` thô để khớp đúng nội dung thật sự lưu vào lịch sử.
