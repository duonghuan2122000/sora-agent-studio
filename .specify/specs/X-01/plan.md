# Plan: X-01 Context-usage thật

File thêm/sửa:
- `app/core/pkg/types/types.go`: thêm `ContextUsage{Used, Total int64}` và `ChatReply{Message Message, ContextUsage ContextUsage}`.
- `app/core/internal/llm/llm.go`: parse thêm field `usage.total_tokens` (optional) từ response; thêm `EstimateTokens(s string) int64` (xấp xỉ 4 ký tự/token) dùng khi API không trả `usage`.
- `app/core/app.go`: `SendMessage` đổi kiểu trả về từ `types.Message` sang `types.ChatReply` — không đổi logic ghép `chatHistory` hiện có (tránh đụng M-09). Tính `used` = tổng token ước lượng/thật của toàn bộ `chatHistory` + reply; `total` = hằng số mặc định (chưa có metadata context window theo model).
- `app/ui/src/shared/types.ts`: thêm `ContextUsage`, `ChatReply` tương ứng.
- `app/ui/src/composables/useChat.ts`: đổi xử lý kết quả `SendMessage` theo `ChatReply`, expose thêm `contextUsage` ref.
- `app/ui/src/views/HoiDapView.vue`: dùng `contextUsage` thật từ `useChat` thay cho hằng số mock `{ used: 24500, total: 100000 }`.
- Cập nhật test liên quan: `app/ui/src/composables/useChat.spec.ts`, `app/ui/src/views/HoiDapView.spec.ts` (mock trả `ChatReply` thay vì `Message` trần), thêm test Go cho ước lượng/trả usage trong `app/core/app_test.go` hoặc file test llm nếu có.

Quyết định kỹ thuật:
- Không có field context-window theo model ở `ModelConnection` → dùng hằng số mặc định (`DefaultContextWindow`) cho `total`, ghi rõ là giả định tạm trong spec/wiki-note, nâng cấp khi làn S lưu được metadata model.
- Ưu tiên `usage.total_tokens` nếu provider trả (nhiều API tương thích OpenAI có hỗ trợ); fallback ước lượng ký tự/4.
- Không đổi hợp đồng `Message`/`ConversationDetail` hiện có — chỉ bọc thêm `ChatReply` làm kiểu trả về mới của `SendMessage`.

Rủi ro/BR liên quan: đụng chung hàm `SendMessage` với M-09 (chỉ thêm, không sửa đoạn ghép system prompt).
