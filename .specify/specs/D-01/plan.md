# Kế hoạch triển khai: D-01 Converter Excel → Markdown

- File mới: `app/core/internal/converter/excel.go`
  - `func SheetsToMarkdown(sheets []parser.Sheet) string` — nối Markdown của mọi sheet, phân cách bằng dòng trống, mỗi sheet có `## <tên>` (chỉ khi >1 sheet thì cần phân biệt, nhưng luôn thêm heading cho nhất quán).
  - `func sheetToMarkdown(s parser.Sheet) string` — build 1 bảng: header = Rows[0], separator `---`, các hàng còn lại.
  - `func escapeCell(v string) string` — thay `|` → `\|`, `\n`/`\r\n` → khoảng trắng.
- Test mới: `app/core/internal/converter/excel_test.go` — nhiều sheet, ô có `|`/xuống dòng, sheet rỗng, danh sách sheet rỗng, so khớp output với chuỗi kỳ vọng viết tay.
- Quyết định: dùng `strings.Builder` build từng bảng; không thêm dependency ngoài (chỉ `strings`, `fmt`).
- Rủi ro: ô trống ở cuối hàng bị cắt (F-01 đã pad rows nên không cần xử lý lại).
