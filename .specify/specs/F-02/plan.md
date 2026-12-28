# Kế hoạch: F-02 Parser Word (.docx)

- File thêm: `app/core/internal/parser/docx.go`, `app/core/internal/parser/docx_test.go`.
- Không thêm dependency ngoài: `.docx` là zip chứa `word/document.xml` — dùng `archive/zip` +
  `encoding/xml` (stdlib) để đọc, không cần thư viện docx ngoài.
- `ParseDocx(path string) ([]Block, error)`: mở zip, tìm `word/document.xml`, decode token-by-token
  (`xml.Decoder.Token`), gặp `<w:p>` hoặc `<w:tbl>` thì `DecodeElement` vào struct trung gian rồi
  map sang `Block`.
- Heading: `w:pPr/w:pStyle/@w:val` khớp `Heading<n>` (không phân biệt hoa/thường) → `Type: "headingN"`.
- List: `w:pPr/w:numPr` tồn tại → `Type: "list"`.
- Paragraph thường (không heading/list, có text) → `Type: "paragraph"`.
- Table: mỗi `w:tbl` → `Block{Type: "table", TableRows: [][]string}`, mỗi `w:tr` → 1 hàng, mỗi
  `w:tc` → join text các đoạn trong ô.
- Rủi ro: style ID heading có thể khác nhau giữa trình tạo file (Word thật vs python-docx) — chỉ
  cam kết khớp pattern phổ biến `HeadingN`/`heading N`, ghi chú giới hạn trong code comment.
- Test: dựng file `.docx` mẫu ngay trong test (ghi zip + XML thủ công bằng `archive/zip`) thay vì
  cần file nhị phân thật — tránh thêm binary fixture vào repo.
