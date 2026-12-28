# Tasks: D-01 Converter Excel → Markdown

- [x] T001 Viết `app/core/internal/converter/excel.go`: `SheetsToMarkdown(sheets []parser.Sheet) string`, `sheetToMarkdown(s parser.Sheet) string`, `escapeCell(v string) string` — mỗi sheet thành 1 bảng Markdown (header + separator + rows), giữ thứ tự hàng/cột, escape `|` và xuống dòng, heading `## <tên sheet>`
- [x] T002 [P] Viết `app/core/internal/converter/excel_test.go`: test nhiều sheet, sheet 1 hàng (chỉ header), ô có `|`/xuống dòng, sheet rỗng, `[]Sheet` rỗng — so khớp output với chuỗi Markdown kỳ vọng
- [x] T003 Chạy `cd app/core && go build ./... && go test ./internal/converter/... -v` ghi log ra `.specify/specs/D-01/evidence/test-output.log`, trích dòng tổng kết (PASS/FAIL) làm bằng chứng
