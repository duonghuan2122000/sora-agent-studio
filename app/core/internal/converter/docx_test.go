package converter

import (
	"testing"

	"sora-agent-studio/core/internal/parser"
)

func TestConvertDocxToMarkdown(t *testing.T) {
	blocks := []parser.Block{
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

	want := "# Chương 1" +
		"\n\n## Mục 1.1" +
		"\n\nĐây là một đoạn văn thường." +
		"\n\n- Mục danh sách 1" +
		"\n\n- Mục danh sách 2" +
		"\n\n| Cột A | Cột B |\n| --- | --- |\n| 1 | 2 |"

	got := ConvertDocxToMarkdown(blocks)
	if got != want {
		t.Fatalf("ConvertDocxToMarkdown() =\n%q\nwant\n%q", got, want)
	}
}

func TestConvertDocxToMarkdown_EmptyTable(t *testing.T) {
	blocks := []parser.Block{
		{Type: "paragraph", Text: "trước bảng"},
		{Type: "table", TableRows: nil},
		{Type: "paragraph", Text: "sau bảng"},
	}
	got := ConvertDocxToMarkdown(blocks)
	want := "trước bảng\n\nsau bảng"
	if got != want {
		t.Fatalf("ConvertDocxToMarkdown() với bảng rỗng =\n%q\nwant\n%q", got, want)
	}
}

func TestConvertDocxToMarkdown_EscapePipeInCell(t *testing.T) {
	blocks := []parser.Block{
		{Type: "table", TableRows: [][]string{{"A|B"}}},
	}
	got := ConvertDocxToMarkdown(blocks)
	want := "| A\\|B |\n| --- |"
	if got != want {
		t.Fatalf("ConvertDocxToMarkdown() escape | =\n%q\nwant\n%q", got, want)
	}
}
