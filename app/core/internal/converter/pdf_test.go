package converter

import (
	"strings"
	"testing"

	"sora-agent-studio/core/internal/parser"
)

func TestPDFToMarkdown_GiuNguyenDoanVan(t *testing.T) {
	pages := []parser.Page{
		{Number: 1, Text: "Doan mot dong mot\ndong hai van thuoc doan mot.\n\nDoan hai cua trang 1."},
		{Number: 2, Text: "Doan dau trang 2."},
	}

	got := PDFToMarkdown(pages)
	want := "Doan mot dong mot dong hai van thuoc doan mot.\n\nDoan hai cua trang 1.\n\nDoan dau trang 2."

	if got != want {
		t.Errorf("muốn:\n%q\nnhận:\n%q", want, got)
	}
}

func TestPDFToMarkdown_KhongMatNoiDung(t *testing.T) {
	pages := []parser.Page{
		{Number: 1, Text: "Alpha"},
		{Number: 2, Text: "Beta"},
		{Number: 3, Text: "Gamma"},
	}

	got := PDFToMarkdown(pages)
	for _, want := range []string{"Alpha", "Beta", "Gamma"} {
		if !strings.Contains(got, want) {
			t.Errorf("muốn kết quả chứa %q, nhận %q", want, got)
		}
	}
}

func TestPDFToMarkdown_BoQuaTrangRong(t *testing.T) {
	pages := []parser.Page{
		{Number: 1, Text: "Noi dung"},
		{Number: 2, Text: ""},
		{Number: 3, Text: "   \n  "},
	}

	got := PDFToMarkdown(pages)
	want := "Noi dung"
	if got != want {
		t.Errorf("muốn %q, nhận %q", want, got)
	}
}

func TestPDFToMarkdown_KhongCoTrang(t *testing.T) {
	got := PDFToMarkdown(nil)
	if got != "" {
		t.Errorf("muốn chuỗi rỗng, nhận %q", got)
	}
}
