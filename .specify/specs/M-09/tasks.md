# Tasks M-09

- [x] T001 Đọc `system_prompt` qua `a.settings.Get` và chèn message `role: "system"` đầu
      `chatHistory` trong `app/core/app.go` (`App.SendMessage`), bỏ qua khi rỗng.
- [x] T002 [P] Thêm `settings` vào `newTestApp` trong `app/core/app_test.go`.
- [x] T003 Test: `TestSendMessageInsertsSystemPrompt` — system_prompt khác rỗng → message đầu
      tiên gửi tới `llm.Chat` có role `system` đúng nội dung.
- [x] T004 Test: `TestSendMessageEmptySystemPromptNotInserted` — system_prompt rỗng → không có
      message system nào trong request.
- [x] T005 Chạy `go test ./app/core/...` (sau khi tạo tạm `frontend/dist` cho embed) và lưu log
      tóm tắt vào `.specify/specs/M-09/evidence/go-test.log`.
