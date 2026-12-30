# Tasks: K-08 — Báo lỗi rõ ràng khi crawl trang không đủ nội dung (SPA)

- [X] T001 Thêm ngưỡng `minCrawledContentLen` + kiểm tra trong `crawlURL` (`app/core/app.go`)
- [X] T002 [P] Viết test trong `app/core/app_test.go`: HTML SPA rỗng → lỗi rõ ràng; HTML bài viết bình thường → vẫn thành công
- [X] T003 Chạy `go build -tags gtk3 ./...`, `go vet -tags gtk3 ./...`, `go test -tags gtk3 ./...`; ghi `.specify/specs/K-08/evidence/testcases.md`
