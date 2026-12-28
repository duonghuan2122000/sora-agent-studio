# wiki-note: F-02 Parser Word (.docx)

- Đã làm: `ParseDocx(path string) ([]Block, error)` trong `app/core/internal/parser/docx.go`,
  đọc `.docx` (zip + `word/document.xml`) bằng `archive/zip` + `encoding/xml` thuần stdlib,
  không thêm dependency ngoài.
- `Block{Type, Text, TableRows}`: Type ∈ `heading1`..`heading6` (theo `w:pPr/w:pStyle/@val`
  khớp pattern `Heading<n>`), `paragraph`, `list` (có `w:pPr/w:numPr`), `table` (TableRows
  là `[][]string`, mỗi ô join text các đoạn trong `w:tc`).
- File code chính: `app/core/internal/parser/docx.go`, test: `app/core/internal/parser/docx_test.go`
  (test dựng file `.docx` mẫu ngay trong test bằng `archive/zip`, không cần binary fixture thật).
- Quyết định/quy tắc mới: parser dùng cách token-by-token `xml.Decoder` để giữ đúng thứ tự
  `<w:p>`/`<w:tbl>` xen kẽ trong `w:body` — các parser file khác (F-01 Excel, F-03 PDF) có thể
  tham khảo pattern này nếu cần đọc XML/OOXML tương tự.
- Giới hạn đã biết: chỉ nhận style id dạng `Heading1`..`Heading6` (không phân biệt hoa/thường,
  có khoảng trắng); style id tuỳ biến khác (template công ty đặt tên khác) sẽ bị coi là
  `paragraph` thường — cần mở rộng regex nếu gặp thực tế.
- Trang wiki nên cập nhật: `wiki/pages/nghiep-vu-cot-loi.md` (mục đọc file Word, nhóm năng lực 2)
  và `wiki/pages/kien-truc-ky-thuat.md` nếu muốn ghi chú quy ước parser OOXML dùng stdlib.
