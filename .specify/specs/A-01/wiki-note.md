# A-01 — Đẩy thẳng .md vào prompt khi file nhỏ

- File mới: `app/core/internal/analysis/prompt.go`, `app/core/internal/analysis/prompt_test.go`.
- `EstimateTokens(content string) int`: ước lượng token theo quy tắc ~4 ký tự/token (không dùng tokenizer thật, tránh phụ thuộc nặng ở bước đầu).
- `IsSmallFile(content string, threshold int) bool`: so ước lượng token với ngưỡng (threshold <= 0 dùng `DefaultSmallFileTokenThreshold = 4000`).
- `BuildDirectPrompt(fileName, mdContent, question string) string`: ghép nội dung .md (đã có từ `GetOrConvert` — D-04) thẳng vào prompt kèm câu hỏi.
- Đặt trong package `internal/analysis` (cạnh A-02 `chunk.go`) vì cùng nhóm "xử lý nội dung .md cho luồng phân tích/RAG".
- **Ngoài phạm vi (để A-05 làm)**: gọi các hàm này từ `App.SendMessage` / luồng gọi LLM thật trong `app/core/app.go`.
- Bằng chứng test: `.specify/specs/A-01/evidence/go-test.txt`.
