# Tasks: V2-01 — Type MessageBlock + parse/serialize content

- [X] T001 Viết `app/core/internal/history/content.go`: type `MessageBlock`, hằng `BlockTypeText`/`BlockTypeFile`, `ParseMessageContent`, `SerializeMessageContent`
- [X] T002 [P] Viết `app/core/internal/history/content_test.go`: test JSON block hợp lệ (parse đúng), plain text cũ (1 block text), text có marker cũ (2 block đúng tên file/nội dung), rỗng (1 block text rỗng), JSON hỏng/không phải mảng block (fallback 1 block text), roundtrip serialize→parse giữ nguyên dữ liệu
- [X] T003 Chạy `go build ./...` + `go test ./...`, chụp bằng chứng vào `.specify/specs/V2-01/evidence/testcases.md`
