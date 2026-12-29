# Danh sách task: K-03

- [x] T001 Tạo `app/core/internal/webcrawl/extract.go`: `ExtractMarkdown(htmlSrc string) (title, markdown string, err error)`
- [x] T002 Tạo `app/core/internal/webcrawl/extract_test.go`: test FR-001..FR-006 (title, bỏ script/style, bỏ nav/footer, heading/p/list → Markdown, không còn thẻ HTML, HTML lỗi → error rõ ràng)
- [x] T003 Chạy `go build -tags gtk3 ./...` + `go test -tags gtk3 ./...` + `go vet -tags gtk3 ./...` + `golangci-lint run --build-tags gtk3 ./internal/webcrawl/...` trong `app/core`
- [x] T004 Ghi bằng chứng vào `.specify/specs/K-03/evidence/summary.md`
