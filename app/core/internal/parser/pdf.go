// Package parser chứa các bộ đọc file văn phòng (PDF, Word, Excel) dùng nội bộ
// core, chưa export qua IPC (xem F-05 cho lớp IPC UploadFile).
package parser

import (
	"fmt"

	"github.com/ledongthuc/pdf"
)

// Page là nội dung text của một trang PDF.
type Page struct {
	Number int
	Text   string
}

// ParsePDF trích xuất text theo từng trang của một file PDF có text layer.
//
// Giới hạn đã biết: PDF dạng scan/ảnh (không có text layer) sẽ không có lỗi,
// nhưng từng trang có thể trả về Text rỗng vì không có nội dung text để đọc —
// OCR cho trường hợp này nằm ngoài phạm vi hạng mục này (xem F-04).
func ParsePDF(path string) ([]Page, error) {
	f, r, err := pdf.Open(path)
	if err != nil {
		return nil, fmt.Errorf("mở file PDF %q: %w", path, err)
	}
	defer func() { _ = f.Close() }()

	numPages := r.NumPage()
	pages := make([]Page, 0, numPages)
	fonts := map[string]*pdf.Font{}

	for i := 1; i <= numPages; i++ {
		p := r.Page(i)
		if p.V.IsNull() {
			pages = append(pages, Page{Number: i, Text: ""})
			continue
		}

		text, err := p.GetPlainText(fonts)
		if err != nil {
			// Trang lỗi/không có text layer: ghi nhận trang rỗng thay vì
			// làm hỏng toàn bộ kết quả của các trang khác.
			pages = append(pages, Page{Number: i, Text: ""})
			continue
		}

		pages = append(pages, Page{Number: i, Text: text})
	}

	return pages, nil
}
