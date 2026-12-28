# Đặc tả tính năng: Converter Excel → Markdown

**Mã PBI**: D-01
**Hạng mục lộ trình**: D-01
**Ngày tạo**: 2026-12-28
**Trạng thái**: Nháp

## Mô tả tổng quan

Sau khi `ParseExcel` (F-01) đọc một file Excel/CSV thành `[]Sheet`, hệ thống cần chuyển đổi mỗi sheet thành một bảng Markdown (`| cột |`), giữ nguyên thứ tự hàng/cột, để hiển thị nội dung `.md` trong chat (M3).

## Kịch bản & luồng người dùng

### Luồng chính

Given đã có `[]Sheet` từ `ParseExcel`,
When hệ thống chuyển đổi sang Markdown,
Then mỗi sheet trở thành một bảng Markdown riêng (có header + separator + các hàng dữ liệu), đúng thứ tự hàng/cột gốc, các bảng của nhiều sheet được nối lại với tiêu đề `## <tên sheet>`.

### Kịch bản chấp nhận

1. Sheet 1 hàng header + N hàng dữ liệu → bảng Markdown có 1 dòng header, 1 dòng separator (`---`), N dòng dữ liệu.
2. Nhiều sheet → mỗi sheet có heading `## <tên sheet>` riêng, các bảng theo đúng thứ tự sheet gốc.
3. Ô chứa ký tự `|` hoặc xuống dòng → được escape (`\|`, thay `\n` bằng khoảng trắng) để không phá cấu trúc bảng Markdown.
4. Sheet chỉ có 1 hàng (không có dữ liệu, chỉ có header) → vẫn trả về bảng hợp lệ (header + separator, không có hàng dữ liệu).

### Trường hợp biên

- Sheet rỗng (0 hàng) → bỏ qua, không render bảng (hoặc render heading kèm ghi chú "(trống)"), không lỗi.
- `[]Sheet` rỗng → trả về chuỗi rỗng, không lỗi.
- Ô trống (`""`) → giữ nguyên là ô trống trong bảng Markdown.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI chuyển mỗi `Sheet` thành một bảng Markdown dạng `| cột |`, giữ đúng thứ tự hàng và cột như `Sheet.Rows`.
- **FR-002**: Hệ thống PHẢI dùng hàng đầu tiên của `Sheet.Rows` làm header bảng; nếu sheet có ≥ 1 hàng, luôn có dòng separator ngay sau header.
- **FR-003**: Hệ thống PHẢI escape ký tự `|` và ký tự xuống dòng trong nội dung ô để không phá cấu trúc bảng.
- **FR-004**: Hệ thống PHẢI gắn heading `## <tên sheet>` trước bảng của mỗi sheet khi chuyển đổi nhiều sheet.
- **FR-005**: Hệ thống PHẢI xử lý sheet rỗng và danh sách sheet rỗng mà không lỗi/crash.

## Tiêu chí thành công

- **SC-001**: Với file mẫu nhiều sheet có header/dữ liệu, output Markdown khớp 100% với file mẫu kỳ vọng (so khớp chuỗi).
- **SC-002**: Ô chứa `|` hoặc xuống dòng được escape đúng, không làm lệch cột khi hiển thị.
- **SC-003**: Sheet rỗng / danh sách sheet rỗng không gây panic hoặc lỗi.

## Giả định

- Input là `[]parser.Sheet{Name, Rows [][]string}` đã có sẵn từ F-01 (`app/core/internal/parser/excel.go`), converter không tự đọc file.
- Hàng đầu tiên luôn được coi là header (đúng với cách Excel/CSV thường dùng); không có cấu hình chọn hàng header khác ở phạm vi này.
- Kiểu dữ liệu ô đã là `string` sẵn từ parser, converter không cần parse lại số/ngày.

## Ngoài phạm vi

- Đọc file Excel/CSV (thuộc F-01, đã xong).
- Cache kết quả convert, IPC `GetOrConvert` (thuộc D-04).
- Hiển thị bảng Markdown trong UI (thuộc làn khác).
