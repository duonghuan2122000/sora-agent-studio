# Tasks: L-01 — Log request/response gửi LLM

- [X] T001 Viết `app/core/internal/llm/logger.go`: `SetLogDir(dir string) error`, `logExchange(baseURL, model string, messages []ChatMessage, content string, usageTokens int64, callErr error)`, dùng `sync.Mutex` bảo vệ ghi file, no-op khi chưa `SetLogDir`
- [X] T002 Sửa `app/core/internal/llm/llm.go`: gọi `logExchange(...)` trước mỗi `return` trong `Chat` (thành công + mọi nhánh lỗi)
- [X] T003 Sửa `app/core/internal/llm/llm.go`: gọi `logExchange(...)` trước mỗi `return` trong `ChatStream` (thành công + mọi nhánh lỗi)
- [X] T004 Sửa `app/core/app.go` (`ServiceStartup`): gọi `llm.SetLogDir(filepath.Join(storageDir, "logs"))` sau khi có `appStorageDir()`; lỗi chỉ log console, không chặn startup
- [X] T005 [P] Viết `app/core/internal/llm/logger_test.go`: test ghi 1 dòng JSON đúng field (messages, model, content, usageTokens); test nhánh lỗi (callErr != nil) ghi đúng field lỗi; test gọi nhiều lần ra nhiều dòng riêng biệt, không ghi đè
- [X] T006 Chạy `go build ./...` + `go test ./...`, chụp bằng chứng vào `.specify/specs/L-01/evidence/testcases.md`
