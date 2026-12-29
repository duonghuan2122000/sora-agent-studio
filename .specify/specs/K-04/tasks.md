# Danh sách task: K-04

- [x] T001 Tạo migration `app/core/database/migrations/0009_web_pages.sql`: bảng `web_pages`
- [x] T002 Tạo `app/core/internal/webcrawl/repository.go`: `Repository.GetOrCrawl(url, ttl, crawl func() (string, string, error)) (string, string, error)`
- [x] T003 Tạo `app/core/internal/webcrawl/repository_test.go`: test crawl lần đầu ghi cache, gọi lại trong TTL không crawl lại, hết TTL crawl lại, crawl lỗi không ghi cache
- [x] T004 Chạy `go build -tags gtk3 ./...` + `go test -tags gtk3 ./...` + `go vet -tags gtk3 ./...` + `golangci-lint run --build-tags gtk3 ./internal/webcrawl/...` trong `app/core`
- [x] T005 Ghi bằng chứng vào `.specify/specs/K-04/evidence/summary.md`
