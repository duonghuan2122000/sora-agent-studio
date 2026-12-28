# Tasks: F-01 Parser Excel

- [ ] T001 Thêm dependency `github.com/xuri/excelize/v2` vào `app/core/go.mod` (`go get` + `go mod tidy` trong `app/core/`)
- [ ] T002 Viết `app/core/internal/parser/excel.go`: định nghĩa `type Sheet struct{ Name string; Rows [][]string }` và hàm `ParseExcel(path string) ([]Sheet, error)` đọc `.xlsx` (excelize) và `.csv` (encoding/csv), pad hàng ngắn về đúng số cột, trả lỗi rõ ràng khi file hỏng/sai định dạng/không đọc được
- [ ] T003 [P] Viết `app/core/internal/parser/excel_test.go`: test file `.xlsx` nhiều sheet, test sheet có ô trống xen giữa, test ô số/ngày, test `.csv`, test file hỏng/không tồn tại trả lỗi
- [ ] T004 Chạy `cd app/core && go build ./... && go test ./internal/parser/... -v` ghi log ra `.specify/specs/F-01/evidence/test-output.log`, trích dòng tổng kết (PASS/FAIL) làm bằng chứng
