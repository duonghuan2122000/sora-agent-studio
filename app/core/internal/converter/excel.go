// Package converter chuyển đổi struct trung gian từ parser sang Markdown.
package converter

import (
	"strings"

	"sora-agent-studio/core/internal/parser"
)

// SheetsToMarkdown chuyển danh sách sheet thành Markdown: mỗi sheet một
// heading "## <tên sheet>" kèm bảng Markdown, giữ đúng thứ tự sheet/hàng/cột.
func SheetsToMarkdown(sheets []parser.Sheet) string {
	parts := make([]string, 0, len(sheets))
	for _, s := range sheets {
		parts = append(parts, "## "+s.Name+"\n\n"+sheetToMarkdown(s))
	}
	return strings.Join(parts, "\n\n")
}

// sheetToMarkdown chuyển một sheet thành một bảng Markdown. Hàng đầu tiên là
// header; nếu sheet có ít nhất 1 hàng thì luôn có dòng separator theo sau.
// Sheet rỗng (0 hàng) trả về chuỗi rỗng.
func sheetToMarkdown(s parser.Sheet) string {
	if len(s.Rows) == 0 {
		return ""
	}

	header := s.Rows[0]
	var b strings.Builder
	writeRow(&b, header)
	writeSeparator(&b, len(header))
	for _, row := range s.Rows[1:] {
		writeRow(&b, row)
	}
	return strings.TrimSuffix(b.String(), "\n")
}

func writeRow(b *strings.Builder, row []string) {
	b.WriteString("|")
	for _, cell := range row {
		b.WriteString(" ")
		b.WriteString(escapeCell(cell))
		b.WriteString(" |")
	}
	b.WriteString("\n")
}

func writeSeparator(b *strings.Builder, cols int) {
	b.WriteString("|")
	for i := 0; i < cols; i++ {
		b.WriteString(" --- |")
	}
	b.WriteString("\n")
}

// escapeCell escape ký tự phá cấu trúc bảng Markdown: "|" được escape thành
// "\|", ký tự xuống dòng được thay bằng khoảng trắng.
func escapeCell(v string) string {
	v = strings.ReplaceAll(v, "|", "\\|")
	v = strings.ReplaceAll(v, "\r\n", " ")
	v = strings.ReplaceAll(v, "\n", " ")
	return v
}
