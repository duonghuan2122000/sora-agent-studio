# Test case — L-01: Log request/response gửi LLM

## T005 — `logExchange` (unit test, `internal/llm/logger_test.go`)

- `TestLogExchangeGhiDungField`: gọi `logExchange` 1 lần (thành công) → đọc lại `llm.log`, đúng 1 dòng JSON chứa `baseUrl`, `model`, `messages`, `content`, `usageTokens`, không có `error`. PASS
- `TestLogExchangeGhiLoi`: gọi `logExchange` với `callErr != nil` → dòng log có field `error` khác rỗng, `content` rỗng. PASS
- `TestLogExchangeNhieuLanGhiNhieuDongRieng`: gọi 2 lần liên tiếp → 2 dòng riêng biệt, đúng thứ tự, không ghi đè. PASS

## T002/T003 — `Chat`/`ChatStream` gọi `logExchange` ở mọi nhánh return

Không viết test tích hợp riêng (đã có `TestChatSuccess`, `TestChatHTTPError`, `TestChatStreamSuccess`... của `llm_test.go` chạy qua không lỗi — xác nhận thêm `defer logExchange(...)` không phá vỡ hành vi cũ của `Chat`/`ChatStream` ở bất kỳ nhánh nào, kể cả lỗi).

## T006 — Build & test tổng hợp

```
# go build ./... (app/core) — pass, không lỗi

# go test ./... (app/core)
ok  	sora-agent-studio/core
ok  	sora-agent-studio/core/cmd/sign-release
ok  	sora-agent-studio/core/internal/analysis
ok  	sora-agent-studio/core/internal/connections
ok  	sora-agent-studio/core/internal/converter
ok  	sora-agent-studio/core/internal/crypto
ok  	sora-agent-studio/core/internal/database
ok  	sora-agent-studio/core/internal/embedding
ok  	sora-agent-studio/core/internal/files
ok  	sora-agent-studio/core/internal/history
ok  	sora-agent-studio/core/internal/llm
ok  	sora-agent-studio/core/internal/parser
ok  	sora-agent-studio/core/internal/settings
ok  	sora-agent-studio/core/internal/tray
ok  	sora-agent-studio/core/internal/update
ok  	sora-agent-studio/core/internal/webcrawl
```

Ghi chú: `golangci-lint` không có sẵn trong môi trường này — bù bằng `go build`/`go vet` (qua `go test`) đầy đủ.
