// Package converter chuyển struct trung gian của parser (xem internal/parser)
// sang nội dung Markdown hiển thị trong chat (xem D-01, D-02 trong docs/lo-trinh.md).
package converter

import (
	"strconv"
	"strings"

	"sora-agent-studio/core/internal/parser"
)

// ConvertDocxToMarkdown chuyển []parser.Block (kết quả ParseDocx) thành Markdown:
// headingN -> N dấu '#', paragraph -> nguyên dòng, list -> "- " mỗi dòng, table ->
// bảng Markdown chuẩn (hàng đầu làm header). Các block cách nhau 1 dòng trống.
func ConvertDocxToMarkdown(blocks []parser.Block) string {
	parts := make([]string, 0, len(blocks))
	for _, b := range blocks {
		switch {
		case strings.HasPrefix(b.Type, "heading"):
			level, err := strconv.Atoi(strings.TrimPrefix(b.Type, "heading"))
			if err != nil || level < 1 {
				level = 1
			}
			parts = append(parts, strings.Repeat("#", level)+" "+b.Text)
		case b.Type == "list":
			// shortcut: Block không phân biệt list có thứ tự (1.) hay không (-),
			// nên luôn render bullet "-"; nâng cấp khi parser bổ sung field.
			parts = append(parts, "- "+b.Text)
		case b.Type == "table":
			if md := tableToMarkdown(b.TableRows); md != "" {
				parts = append(parts, md)
			}
		default: // paragraph và các loại khác chưa biết -> in nguyên text
			parts = append(parts, b.Text)
		}
	}
	return strings.Join(parts, "\n\n")
}

func tableToMarkdown(rows [][]string) string {
	if len(rows) == 0 {
		return ""
	}
	lines := make([]string, 0, len(rows)+1)
	lines = append(lines, "| "+strings.Join(escapeCells(rows[0]), " | ")+" |")
	sep := make([]string, len(rows[0]))
	for i := range sep {
		sep[i] = "---"
	}
	lines = append(lines, "| "+strings.Join(sep, " | ")+" |")
	for _, row := range rows[1:] {
		lines = append(lines, "| "+strings.Join(escapeCells(row), " | ")+" |")
	}
	return strings.Join(lines, "\n")
}

func escapeCells(cells []string) []string {
	out := make([]string, len(cells))
	for i, c := range cells {
		out[i] = strings.ReplaceAll(c, "|", "\\|")
	}
	return out
}
