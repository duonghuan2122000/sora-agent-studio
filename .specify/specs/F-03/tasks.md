# Tasks: F-03 Parser PDF (text layer)

- [x] T001 Thêm dependency `github.com/ledongthuc/pdf` vào `app/core/go.mod`/`go.sum` (`go get github.com/ledongthuc/pdf` trong `app/core/`)
- [x] T002 Tạo `app/core/internal/parser/pdf.go`: struct `Page{Number int; Text string}`, hàm `ParsePDF(path string) ([]Page, error)` đọc text theo trang bằng `ledongthuc/pdf`, doc comment ghi rõ giới hạn chưa xử lý PDF scan
- [x] T003 [P] Viết `app/core/internal/parser/pdf_test.go`: test PDF nhiều trang (sinh PDF mẫu tối giản trong `TestMain`/helper, không commit file nhị phân), test file không tồn tại trả lỗi, test file không phải PDF hợp lệ trả lỗi
- [x] T004 Chạy `cd app/core && go build ./... && go test ./internal/parser/... -v 2>&1 | tail -40`, ghi log tóm tắt vào `.specify/specs/F-03/evidence/test-output.txt`
- [x] T005 Chạy `cd app/core && golangci-lint run ./internal/parser/...` (hoặc toàn bộ nếu nhanh), ghi kết quả vào evidence; sửa lỗi lint nếu có
