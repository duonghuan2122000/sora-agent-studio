# Danh sách task: K-01

- [x] T001 Tạo `app/core/internal/webcrawl/detect.go`: hàm `ExtractURL(text string) (string, bool)`
- [x] T002 Tạo `app/core/internal/webcrawl/detect_test.go`: test FR-001..FR-004 (URL giữa câu, không có URL, nhiều URL lấy cái đầu, dấu câu/ngoặc bao quanh)
- [x] T003 Chạy `go build ./...` + `go test -tags gtk3 ./...` + `go vet -tags gtk3 ./...` trong `app/core`
- [x] T004 Ghi bằng chứng vào `.specify/specs/K-01/evidence/summary.md`
