# Wiki-note M-10 — Giới hạn lịch sử gửi LLM theo ngân sách token

- Đã làm: `app/core/app.go::SendMessage` giờ cắt bớt message cũ nhất trong lịch sử hội
  thoại (không tính message system) khi tổng ước lượng token (tái dùng
  `llm.EstimateTokens`) vượt hằng số `defaultHistoryTokenBudget = 4096`. Hàm mới
  `trimHistoryToTokenBudget(history []llm.ChatMessage, budget int64)` thực hiện việc cắt,
  luôn giữ message cuối cùng (câu hỏi mới nhất) dù một mình nó đã vượt ngưỡng, giữ nguyên
  thứ tự phần còn lại.
- File code chính: `app/core/app.go` (thêm `defaultHistoryTokenBudget`,
  `trimHistoryToTokenBudget`; `SendMessage` build `convHistory` riêng, trim, rồi mới nối
  với message system đã chèn sẵn — system không bị cắt).
- Quyết định/quy tắc mới: ngưỡng token là hằng số cứng (chưa đọc từ `app_settings`) —
  theo đúng phạm vi dòng lộ trình M-10 ("hằng số hoặc app_settings"), chọn hằng số cho
  gọn, có thể nâng cấp sau nếu cần cấu hình qua UI.
- Test: `app/core/app_test.go` — thêm `TestSendMessageTrimsHistoryOverTokenBudget` (tích
  hợp qua `SendMessage`, dựng 10 message cũ dài vượt ngưỡng, kiểm tra request gửi tới
  `llm.Chat` chỉ còn message gần nhất + luôn có system đầu và câu hỏi mới cuối) và
  `TestTrimHistoryToTokenBudgetKeepsLatestAndOrder` (unit test thuần cho hàm trim).
- Trang wiki nên cập nhật: `wiki/pages/nghiep-vu-cot-loi.md` (luồng Hỏi đáp — ghi chú
  giới hạn ngữ cảnh gửi LLM) và `wiki/pages/kien-truc-ky-thuat.md` (nếu có mục mô tả
  `SendMessage`/`app.go`).
