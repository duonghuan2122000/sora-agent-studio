// Package parser chứa các parser đọc file văn phòng (Word, Excel, PDF...) thành
// struct trung gian dùng chung cho đọc file và converter sang Markdown (xem F-02,
// D-02 trong docs/lo-trinh.md). Package nội bộ, không export qua IPC.
package parser

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"regexp"
	"strings"
)

// Block là một khối nội dung trung gian trích từ file Word, theo thứ tự xuất hiện
// trong tài liệu gốc.
//
// Type nhận một trong các giá trị: "heading1".."heading6", "paragraph", "list",
// "table". Với Type == "table", Text để trống và TableRows chứa dữ liệu bảng
// (mỗi phần tử là 1 hàng, mỗi hàng là text các ô theo thứ tự cột).
type Block struct {
	Type      string
	Text      string
	TableRows [][]string
}

// headingStyle khớp style id heading kiểu "Heading1"/"heading 2"/"Heading 3" (Word
// và các trình tạo .docx khác nhau đặt tên hơi khác nhau) — chỉ cam kết khớp pattern
// phổ biến này, style id tuỳ biến khác sẽ bị coi là paragraph thường.
var headingStyle = regexp.MustCompile(`(?i)^heading\s*([1-6])$`)

// wordParagraph ánh xạ phần tử <w:p> cần thiết để phân loại heading/list/paragraph.
type wordParagraph struct {
	XMLName xml.Name `xml:"p"`
	PPr     struct {
		PStyle struct {
			Val string `xml:"val,attr"`
		} `xml:"pStyle"`
		NumPr *struct {
		} `xml:"numPr"`
	} `xml:"pPr"`
	Runs []struct {
		Text string `xml:"t"`
	} `xml:"r"`
}

func (p wordParagraph) text() string {
	parts := make([]string, 0, len(p.Runs))
	for _, r := range p.Runs {
		parts = append(parts, r.Text)
	}
	return strings.Join(parts, "")
}

// wordTable ánh xạ phần tử <w:tbl>.
type wordTable struct {
	XMLName xml.Name `xml:"tbl"`
	Rows    []struct {
		Cells []struct {
			Paragraphs []wordParagraph `xml:"p"`
		} `xml:"tc"`
	} `xml:"tr"`
}

func (t wordTable) rows() [][]string {
	rows := make([][]string, 0, len(t.Rows))
	for _, r := range t.Rows {
		row := make([]string, 0, len(r.Cells))
		for _, c := range r.Cells {
			texts := make([]string, 0, len(c.Paragraphs))
			for _, p := range c.Paragraphs {
				texts = append(texts, p.text())
			}
			row = append(row, strings.Join(texts, " "))
		}
		rows = append(rows, row)
	}
	return rows
}

// ParseDocx đọc file Word (.docx) tại path và trả về danh sách Block theo thứ tự
// xuất hiện trong tài liệu: heading, đoạn văn, danh sách, bảng.
func ParseDocx(path string) ([]Block, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return nil, fmt.Errorf("mở file .docx %q: %w", path, err)
	}
	defer func() { _ = zr.Close() }()

	var docFile *zip.File
	for _, f := range zr.File {
		if f.Name == "word/document.xml" {
			docFile = f
			break
		}
	}
	if docFile == nil {
		return nil, fmt.Errorf("file %q không phải .docx hợp lệ: thiếu word/document.xml", path)
	}

	rc, err := docFile.Open()
	if err != nil {
		return nil, fmt.Errorf("đọc word/document.xml trong %q: %w", path, err)
	}
	defer func() { _ = rc.Close() }()

	return decodeBlocks(rc)
}

func decodeBlocks(r io.Reader) ([]Block, error) {
	dec := xml.NewDecoder(r)
	var blocks []Block

	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("parse XML document.xml: %w", err)
		}

		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}

		switch se.Name.Local {
		case "p":
			var p wordParagraph
			if err := dec.DecodeElement(&p, &se); err != nil {
				return nil, fmt.Errorf("parse đoạn văn: %w", err)
			}
			text := p.text()
			if strings.TrimSpace(text) == "" {
				continue
			}
			blocks = append(blocks, Block{Type: paragraphType(p), Text: text})
		case "tbl":
			var t wordTable
			if err := dec.DecodeElement(&t, &se); err != nil {
				return nil, fmt.Errorf("parse bảng: %w", err)
			}
			blocks = append(blocks, Block{Type: "table", TableRows: t.rows()})
		}
	}

	return blocks, nil
}

func paragraphType(p wordParagraph) string {
	if m := headingStyle.FindStringSubmatch(p.PPr.PStyle.Val); m != nil {
		return "heading" + m[1]
	}
	if p.PPr.NumPr != nil {
		return "list"
	}
	return "paragraph"
}
