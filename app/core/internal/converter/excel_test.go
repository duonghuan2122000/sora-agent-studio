package converter

import (
	"testing"

	"sora-agent-studio/core/internal/parser"
)

func TestSheetsToMarkdown_MultipleSheets(t *testing.T) {
	sheets := []parser.Sheet{
		{Name: "Sheet1", Rows: [][]string{{"A", "B"}, {"1", "2"}}},
		{Name: "Sheet2", Rows: [][]string{{"X"}, {"y"}}},
	}
	want := "## Sheet1\n\n" +
		"| A | B |\n| --- | --- |\n| 1 | 2 |\n\n" +
		"## Sheet2\n\n" +
		"| X |\n| --- |\n| y |"
	got := SheetsToMarkdown(sheets)
	if got != want {
		t.Fatalf("got:\n%q\nwant:\n%q", got, want)
	}
}

func TestSheetToMarkdown_HeaderOnly(t *testing.T) {
	s := parser.Sheet{Name: "H", Rows: [][]string{{"A", "B"}}}
	want := "| A | B |\n| --- | --- |"
	if got := sheetToMarkdown(s); got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestSheetToMarkdown_EscapesPipeAndNewline(t *testing.T) {
	s := parser.Sheet{Name: "E", Rows: [][]string{{"col"}, {"a|b"}, {"line1\nline2"}}}
	want := "| col |\n| --- |\n| a\\|b |\n| line1 line2 |"
	if got := sheetToMarkdown(s); got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestSheetToMarkdown_EmptySheet(t *testing.T) {
	s := parser.Sheet{Name: "Empty", Rows: [][]string{}}
	if got := sheetToMarkdown(s); got != "" {
		t.Fatalf("expected empty string, got %q", got)
	}
}

func TestSheetsToMarkdown_EmptyList(t *testing.T) {
	if got := SheetsToMarkdown(nil); got != "" {
		t.Fatalf("expected empty string, got %q", got)
	}
}
