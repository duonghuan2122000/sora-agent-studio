// Package converter chuyển kết quả parser (PDF/Word/Excel) sang Markdown.
package converter

import (
	"regexp"
	"strings"

	"sora-agent-studio/core/internal/parser"
)

// blankLines nhận diện 2+ dòng trống liên tiếp để tách đoạn văn.
var blankLines = regexp.MustCompile(`\n\s*\n+`)

// PDFToMarkdown nối text theo trang của ParsePDF thành Markdown dạng đoạn văn.
//
// Chưa đoán heading phức tạp ở bước này (xem D-03 trong docs/lo-trinh.md):
// mỗi trang giữ nguyên các đoạn văn (ngắt bởi dòng trống), các đoạn được nối
// bằng một dòng trống; khoảng trắng thừa trong một đoạn được gộp về một dấu
// cách để đoạn văn liền mạch.
func PDFToMarkdown(pages []parser.Page) string {
	var paragraphs []string

	for _, p := range pages {
		text := strings.TrimSpace(p.Text)
		if text == "" {
			continue
		}
		for _, para := range blankLines.Split(text, -1) {
			para = normalizeParagraph(para)
			if para != "" {
				paragraphs = append(paragraphs, para)
			}
		}
	}

	return strings.Join(paragraphs, "\n\n")
}

// normalizeParagraph gộp khoảng trắng/xuống dòng trong một đoạn thành dấu cách,
// giữ nội dung không mất nhưng loại bỏ ngắt dòng ngẫu nhiên do PDF line-break.
func normalizeParagraph(para string) string {
	fields := strings.Fields(para)
	return strings.Join(fields, " ")
}
