# Tasks: K-07 — Set User-Agent giống trình duyệt thật cho crawl URL

- [X] T001 Thêm header `User-Agent`/`Accept`/`Accept-Language` vào request trong `app/core/internal/webcrawl/fetch.go`
- [X] T002 [P] Viết test trong `app/core/internal/webcrawl/fetch_test.go`: mock server kiểm tra request nhận đúng 3 header
- [X] T003 Chạy `go build -tags gtk3 ./...`, `go vet -tags gtk3 ./...`, `go test -tags gtk3 ./...`; crawl thử 1 URL thật (Wikipedia) xác nhận không còn 403; ghi `.specify/specs/K-07/evidence/testcases.md`
