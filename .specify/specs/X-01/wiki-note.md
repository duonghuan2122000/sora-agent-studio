# Wiki note: X-01 Context-usage thật

- Đã làm: BE `App.SendMessage` giờ trả `types.ChatReply{Message, ContextUsage{Used, Total}}` thay vì `types.Message` trần. FE `useChat` composable expose thêm `contextUsage` ref, `HoiDapView` dùng ref này cho `ContextUsageBadge` thay số mock cứng.
- File code chính: `app/core/pkg/types/types.go` (thêm `ContextUsage`, `ChatReply`), `app/core/internal/llm/llm.go` (thêm `ChatResult`, `EstimateTokens`, parse `usage.total_tokens` nếu provider trả), `app/core/app.go` (`SendMessage`), `app/ui/src/shared/types.ts`, `app/ui/src/composables/useChat.ts`, `app/ui/src/views/HoiDapView.vue`, `app/ui/wailsjs/go/main/App.d.ts` + `wailsjs/go/models.ts` (bindings sửa tay vì không có wails CLI trong môi trường cloud).
- Quyết định/quy tắc mới:
  - `used` = số token thật từ `response.usage.total_tokens` nếu provider trả; fallback ước lượng ~4 ký tự/token (`llm.EstimateTokens`) cộng dồn toàn bộ `chatHistory` (đã gồm lịch sử cũ) + câu trả lời.
  - `total` = hằng số `defaultContextWindow = 8192` trong `app.go` (chưa có metadata context window theo model/kết nối ở làn S) — cần nâng cấp khi S lưu được thông tin này.
  - Không đổi logic ghép `chatHistory`/`system_prompt` đã có trong `SendMessage` để tránh xung đột với M-09 đang chạy song song.
- Trang wiki nên cập nhật: `wiki/pages/kien-truc-ky-thuat.md` (hợp đồng IPC mới `ChatReply`), `wiki/pages/nghiep-vu-cot-loi.md` (context-usage giờ là số thật, kèm giả định `total` tạm thời cố định).
