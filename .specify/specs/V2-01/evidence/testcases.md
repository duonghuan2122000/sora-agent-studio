# Test case — V2-01: Type MessageBlock + parse/serialize content

## T002 — `ParseMessageContent`/`SerializeMessageContent` (`internal/history/content_test.go`)

- `TestParseMessageContentJSONBlockHopLe`: input JSON mảng block hợp lệ → parse đúng 2 block (text + file), đúng field. PASS
- `TestParseMessageContentPlainTextCu`: input plain text cũ (không JSON, không marker) → đúng 1 block text, nội dung nguyên văn. PASS
- `TestParseMessageContentMarkerCu`: input text có chỉ báo `<!--sora-file:...-->` cũ (V-06) → đúng 2 block: text (phần trước marker) + file (đúng tên file). PASS
- `TestParseMessageContentMarkerCuThieuDuoiMd`: marker thiếu đuôi `.md` → tự thêm `.md`. PASS
- `TestParseMessageContentRong`: input rỗng `""` → đúng 1 block text rỗng, không lỗi. PASS
- `TestParseMessageContentDuLieuHong`: JSON hỏng/không phải mảng block (`"123"`, `"[]"`, chuỗi JSON hợp lệ nhưng không phải mảng...) → fallback đúng 1 block text nguyên văn, không lỗi/crash. PASS
- `TestSerializeThenParseRoundtrip`: `SerializeMessageContent` rồi `ParseMessageContent` lại → ra đúng y hệt danh sách block ban đầu. PASS

## T003 — Build & test tổng hợp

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

Ghi chú: `golangci-lint` không có sẵn trong môi trường này — bù bằng `go build`/`go vet` (qua `go test`) đầy đủ. Hạng mục này chưa đụng `app.go`/`SendMessage`/FE — đúng phạm vi đã khai trong spec (V2-02/V2-03 sẽ nối tiếp).
