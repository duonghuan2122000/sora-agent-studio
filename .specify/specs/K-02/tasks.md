# Danh sách task: K-02

- [x] T001 Tạo `app/core/internal/webcrawl/fetch.go`: `Fetch(ctx, rawURL) (FetchResult, error)` với timeout, giới hạn kích thước, chặn SSRF qua `DialContext` tuỳ chỉnh
- [x] T002 Tạo `app/core/internal/webcrawl/fetch_test.go`: test fetch thành công (httptest), vượt kích thước, scheme sai, chặn IP loopback/private/link-local, redirect vẫn bị chặn SSRF
- [x] T003 Chạy `go build -tags gtk3 ./...` + `go test -tags gtk3 ./...` + `go vet -tags gtk3 ./...` + `golangci-lint run --build-tags gtk3 ./internal/webcrawl/...` trong `app/core`
- [x] T004 Ghi bằng chứng vào `.specify/specs/K-02/evidence/summary.md`
