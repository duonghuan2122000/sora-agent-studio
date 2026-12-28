# Plan M-09 (chế độ gọn)

File sửa:
- `app/core/app.go` — trong `App.SendMessage`, sau khi lấy `detail` (lịch sử hội thoại), gọi
  `a.settings.Get("system_prompt")`; nếu khác rỗng, `append` message `llm.ChatMessage{Role:
  "system", Content: systemPrompt}` vào đầu `chatHistory` trước khi append các message cũ.
- `app/core/app_test.go` — thêm `settings` vào `newTestApp`; 2 test case mới
  (`TestSendMessageInsertsSystemPrompt`, `TestSendMessageEmptySystemPromptNotInserted`) bắt request
  body gửi tới mock LLM server, kiểm tra message đầu tiên.

Quyết định kỹ thuật:
- Dùng lại `settings.Repository.Get` có sẵn từ S-06, không thêm API mới.
- Không đổi struct/interface công khai, không đụng `pkg/types`, `pkg/events`.

Rủi ro / BR liên quan:
- X-01 cũng sửa `App.SendMessage` song song (context usage) — chỉ chèn 1 dòng, không refactor
  cấu trúc hàm để giảm khả năng conflict khi merge.
