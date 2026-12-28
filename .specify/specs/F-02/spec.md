# Đặc tả tính năng: Parser Word (.docx)

**Mã PBI**: F-02
**Hạng mục lộ trình**: F-02
**Ngày tạo**: 2026-12-28
**Trạng thái**: Hoàn tất

## Mô tả tổng quan

Parser đọc file Word (`.docx`), trích heading, đoạn văn, bảng, danh sách thành struct
trung gian `[]Block{Type, Text, TableRows...}` — nền tảng cho đọc file (BR 3.2) và
converter Word→Markdown (D-02) sau này. Phạm vi chỉ hạng mục này, không làm D-02/F-05.

## Yêu cầu chức năng

- **FR-001**: Package `internal/parser` có hàm `ParseDocx(path string) ([]Block, error)`
  đọc file `.docx` hợp lệ.
- **FR-002**: Nhận diện heading nhiều cấp (Heading 1..6) → `Block{Type: "heading1".."heading6", Text}`.
- **FR-003**: Đoạn văn thường → `Block{Type: "paragraph", Text}`.
- **FR-004**: Danh sách (numbered/bulleted) → `Block{Type: "list", Text}` theo từng item.
- **FR-005**: Bảng → `Block{Type: "table", TableRows: [][]string}` (mỗi hàng là 1 mảng text các ô).
- **FR-006**: File không đọc được / không phải `.docx` hợp lệ → trả lỗi rõ ràng, không panic.

## Tiêu chí thành công

- **SC-001**: `go test ./internal/parser/...` qua, có file mẫu test heading nhiều cấp, bảng, list.
- **SC-002**: `go build ./...` và `golangci-lint run` qua (đã trừ hao giới hạn môi trường, xem evidence).
