# wiki-note: D-01 Converter Excel → Markdown

- Đã làm: thêm `SheetsToMarkdown([]parser.Sheet) string` chuyển mỗi sheet thành 1 bảng Markdown, giữ thứ tự hàng/cột, escape `|` và xuống dòng trong ô, heading `## <tên sheet>` cho mỗi sheet.
- File code chính: `app/core/internal/converter/excel.go` (public: `SheetsToMarkdown`; private: `sheetToMarkdown`, `escapeCell`), test `app/core/internal/converter/excel_test.go`.
- Quyết định/quy tắc mới:
  - Hàng đầu tiên của `Sheet.Rows` luôn là header bảng Markdown (không cấu hình chọn hàng khác).
  - Sheet rỗng → bỏ qua bảng, chỉ giữ heading; `[]Sheet` rỗng → trả về chuỗi rỗng.
  - Package `converter` (mới) nằm cạnh `parser` trong `app/core/internal/`, dùng `[]parser.Sheet` làm input, không tự đọc file.
- Trang wiki nên cập nhật: `wiki/pages/kien-truc-ky-thuat.md` (bổ sung `internal/converter/` vào cấu trúc `app/core`), `wiki/pages/lo-trinh-va-lan.md` (D-01 chuyển sang xong, phụ thuộc cho D-04 đã thỏa).
