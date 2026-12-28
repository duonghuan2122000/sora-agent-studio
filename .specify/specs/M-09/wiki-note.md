# Wiki note M-09

- Đã làm: `App.SendMessage` (BE) giờ đọc `system_prompt` qua `settings.Repository.Get` và chèn
  thành message `role: "system"` đầu tiên trong `chatHistory` gửi `llm.Chat`, nếu `system_prompt`
  rỗng thì bỏ qua (không chèn).
- File code chính: `app/core/app.go` (hàm `SendMessage`), `app/core/app_test.go` (test mới).
- Quyết định/quy tắc mới: không có API mới; dùng lại `settings.Repository.Get("system_prompt")`
  có sẵn từ S-06. Không refactor cấu trúc `SendMessage` ngoài phần chèn system prompt, để tránh
  conflict với X-01 đang sửa song song cùng hàm.
- Trang wiki nên cập nhật: `wiki/pages/kien-truc-ky-thuat.md` (mục liên quan tới luồng
  `SendMessage` / hợp đồng gửi LLM) — ghi rằng `chatHistory` gửi lên LLM nay có thể có message
  system đầu tiên khi `system_prompt` khác rỗng.
