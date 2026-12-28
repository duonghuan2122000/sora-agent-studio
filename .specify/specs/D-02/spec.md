# Spec: D-02 — Converter Word → Markdown

**Mã PBI**: D-02
**Hạng mục lộ trình**: D-02

## Mô tả

Hạng mục lộ trình D-02: Converter Word → Markdown: heading → `#`/`##`, bảng → bảng Markdown, list → `-`/`1.`

- Phạm vi: BE, ước lượng giờ: 2, phụ thuộc: F-02 (✅ đã xong)
- Tiêu chí xong: `internal/converter/docx.go`; unit test tương tự D-01
- Phạm vi chỉ gồm đúng hạng mục này, làm xong dưới 4 giờ.

## Input

`[]parser.Block` (đã có ở `app/core/internal/parser/docx.go`, từ `ParseDocx`): `Block{Type, Text, TableRows}`, `Type` ∈ `heading1..heading6`/`paragraph`/`list`/`table`.

## Output

Một hàm `ConvertDocxToMarkdown(blocks []parser.Block) string` (package `internal/converter`, file `docx.go`) chuyển `[]Block` thành chuỗi Markdown:

- `headingN` → `N` dấu `#` + space + Text.
- `paragraph` → Text nguyên dòng.
- `list` → mỗi block list liên tiếp là 1 dòng `- Text` (không có thông tin số thứ tự trong `Block`, nên dùng gạch đầu dòng `-` cho mọi list, không phân biệt numbered — ghi rõ giới hạn này trong comment code).
- `table` → bảng Markdown chuẩn: hàng đầu là header, dòng phân cách `---`, các hàng sau là dữ liệu. Nếu bảng chỉ có 1 hàng, hàng đó vẫn là header với dòng phân cách rỗng cột tương ứng.
- Các block cách nhau 1 dòng trống.

## Ràng buộc / rủi ro

- `Block.Type` list không phân biệt "- " và "1." → converter mặc định dùng "- " (bullet), không đoán numbered list. Ghi `shortcut` trong code.
- Không chỉnh sửa parser (F-02 đã xong, không đổi hợp đồng `Block`).

## Ngoài phạm vi

- Cache kết quả convert (D-04).
- IPC method bind (nằm ở F-05/D-04).
