# Tasks: F-02 Parser Word (.docx)

- [x] T001 Viết `app/core/internal/parser/docx.go`: `Block` struct, `ParseDocx(path string) ([]Block, error)` đọc zip/XML, nhận diện heading/paragraph/list/table.
- [x] T002 Viết `app/core/internal/parser/docx_test.go`: helper dựng file `.docx` mẫu (heading nhiều cấp, đoạn văn, bảng, list) trong thư mục tạm, test `ParseDocx` trả đúng `[]Block`.
- [x] T003 [P] Test case lỗi: file không tồn tại / không phải zip hợp lệ → `ParseDocx` trả error, không panic.
- [x] T004 Chạy `go test ./internal/parser/... -v`, `go build ./...`, `golangci-lint run` (nếu có sẵn trong môi trường) — ghi log tóm tắt vào `.specify/specs/F-02/evidence/test-output.txt`.
