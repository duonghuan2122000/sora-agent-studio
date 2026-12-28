package parser

import (
	"archive/zip"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// buildTestDocx dựng 1 file .docx tối thiểu (chỉ [Content_Types].xml + word/document.xml,
// đủ để ParseDocx đọc được) trong thư mục tạm của test, tránh phải commit file nhị phân mẫu.
func buildTestDocx(t *testing.T, documentXML string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "sample.docx")

	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("tạo file tạm: %v", err)
	}
	defer func() { _ = f.Close() }()

	zw := zip.NewWriter(f)

	ct, err := zw.Create("[Content_Types].xml")
	if err != nil {
		t.Fatalf("tạo [Content_Types].xml: %v", err)
	}
	if _, err := ct.Write([]byte(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"/>`)); err != nil {
		t.Fatalf("ghi [Content_Types].xml: %v", err)
	}

	doc, err := zw.Create("word/document.xml")
	if err != nil {
		t.Fatalf("tạo word/document.xml: %v", err)
	}
	if _, err := doc.Write([]byte(documentXML)); err != nil {
		t.Fatalf("ghi word/document.xml: %v", err)
	}

	if err := zw.Close(); err != nil {
		t.Fatalf("đóng zip writer: %v", err)
	}
	return path
}

const sampleDocumentXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
  <w:body>
    <w:p><w:pPr><w:pStyle w:val="Heading1"/></w:pPr><w:r><w:t>Chương 1</w:t></w:r></w:p>
    <w:p><w:pPr><w:pStyle w:val="Heading2"/></w:pPr><w:r><w:t>Mục 1.1</w:t></w:r></w:p>
    <w:p><w:r><w:t>Đây là một đoạn văn thường.</w:t></w:r></w:p>
    <w:p><w:pPr><w:numPr><w:ilvl w:val="0"/><w:numId w:val="1"/></w:numPr></w:pPr><w:r><w:t>Mục danh sách 1</w:t></w:r></w:p>
    <w:p><w:pPr><w:numPr><w:ilvl w:val="0"/><w:numId w:val="1"/></w:numPr></w:pPr><w:r><w:t>Mục danh sách 2</w:t></w:r></w:p>
    <w:tbl>
      <w:tr>
        <w:tc><w:p><w:r><w:t>Cột A</w:t></w:r></w:p></w:tc>
        <w:tc><w:p><w:r><w:t>Cột B</w:t></w:r></w:p></w:tc>
      </w:tr>
      <w:tr>
        <w:tc><w:p><w:r><w:t>1</w:t></w:r></w:p></w:tc>
        <w:tc><w:p><w:r><w:t>2</w:t></w:r></w:p></w:tc>
      </w:tr>
    </w:tbl>
  </w:body>
</w:document>`

func TestParseDocx_HeadingParagraphListTable(t *testing.T) {
	path := buildTestDocx(t, sampleDocumentXML)

	blocks, err := ParseDocx(path)
	if err != nil {
		t.Fatalf("ParseDocx lỗi: %v", err)
	}

	want := []Block{
		{Type: "heading1", Text: "Chương 1"},
		{Type: "heading2", Text: "Mục 1.1"},
		{Type: "paragraph", Text: "Đây là một đoạn văn thường."},
		{Type: "list", Text: "Mục danh sách 1"},
		{Type: "list", Text: "Mục danh sách 2"},
		{Type: "table", TableRows: [][]string{
			{"Cột A", "Cột B"},
			{"1", "2"},
		}},
	}

	if !reflect.DeepEqual(blocks, want) {
		t.Fatalf("blocks không khớp.\ncó:   %#v\nmuốn: %#v", blocks, want)
	}
}

func TestParseDocx_FileKhongTonTai(t *testing.T) {
	_, err := ParseDocx(filepath.Join(t.TempDir(), "khong-ton-tai.docx"))
	if err == nil {
		t.Fatal("muốn lỗi khi file không tồn tại, nhưng không có lỗi")
	}
}

func TestParseDocx_FileKhongPhaiZipHopLe(t *testing.T) {
	path := filepath.Join(t.TempDir(), "khong-phai-docx.docx")
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("tạo file tạm: %v", err)
	}
	if _, err := f.Write([]byte("không phải zip")); err != nil {
		t.Fatalf("ghi file: %v", err)
	}
	_ = f.Close()

	_, err = ParseDocx(path)
	if err == nil {
		t.Fatal("muốn lỗi khi file không phải zip hợp lệ, nhưng không có lỗi")
	}
}
