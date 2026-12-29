# Danh sách task: K-05

- [x] T001 Sửa `app/core/app.go`: thêm field `webcrawl`, `crawlURL` var, `buildURLContextMessages`, nhánh trong `SendMessage`
- [x] T002 Sửa `app/core/app_test.go`: thêm `webcrawl` vào `newTestApp`; test URL + crawl thành công (mock `crawlURL`) → dữ liệu tham khảo có trong request tới model; test crawl lỗi → `SendMessage` trả lỗi, không gọi model với dữ liệu rỗng; test câu hỏi có cả URL và file; test không có URL → hành vi không đổi
- [x] T003 Chạy `go build -tags gtk3 ./...` + `go test -tags gtk3 ./...` + `go vet -tags gtk3 ./...` + `golangci-lint run --build-tags gtk3 ./...` trong `app/core`
- [x] T004 Ghi bằng chứng vào `.specify/specs/K-05/evidence/summary.md`
