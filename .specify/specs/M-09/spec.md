# Spec M-09

**Mã PBI**: M-09
**Hạng mục lộ trình**: M-09

## Mô tả

`SendMessage` (M-08) đọc `system_prompt` đã lưu (S-06) và chèn thành message `role: "system"` đầu
tiên trong `chatHistory` gửi lên LLM (hiện đang thiếu hoàn toàn) — nếu `system_prompt` rỗng thì
không chèn message system.

- Phạm vi: BE
- Giờ: 1
- Phụ thuộc: M-08 (✅), S-06 (✅)

## Tiêu chí xong

Unit test: `SendMessage` với `system_prompt` đã lưu khác rỗng → message đầu tiên gửi tới
`llm.Chat` có `Role == "system"` đúng nội dung; `system_prompt` rỗng → không có message system
nào trong request.

## Ghi chú

Phạm vi chỉ gồm đúng hạng mục này. Không đụng `app/core/internal/settings` (dùng API `Get` sẵn có
từ S-06). Không mở rộng sang M-10 (giới hạn token lịch sử) hay X-01 — chạy song song, tránh đụng
thêm vào `App.SendMessage` ngoài phần cần thiết.
