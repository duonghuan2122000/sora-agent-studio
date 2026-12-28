package parser

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// buildTestPDF dựng một file PDF tối giản (không nén, font chuẩn Helvetica)
// với một trang cho mỗi chuỗi text truyền vào. Tránh phải commit file PDF
// nhị phân mẫu trong repo.
func buildTestPDF(texts []string) []byte {
	var objects []string

	// 1: Catalog, 2: Pages
	objects = append(objects, "<< /Type /Catalog /Pages 2 0 R >>")
	pageRefs := make([]string, len(texts))
	for i := range texts {
		pageRefs[i] = fmt.Sprintf("%d 0 R", 3+i*2)
	}
	objects = append(objects, fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>",
		strings.Join(pageRefs, " "), len(texts)))

	fontObjNum := 3 + len(texts)*2
	for i, text := range texts {
		pageObjNum := 3 + i*2
		contentObjNum := pageObjNum + 1
		objects = append(objects, fmt.Sprintf(
			"<< /Type /Page /Parent 2 0 R /Resources << /Font << /F1 %d 0 R >> >> /MediaBox [0 0 200 200] /Contents %d 0 R >>",
			fontObjNum, contentObjNum))

		stream := fmt.Sprintf("BT /F1 12 Tf 10 100 Td (%s) Tj ET", escapePDFString(text))
		objects = append(objects, fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream))
	}

	objects = append(objects, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")

	var buf strings.Builder
	buf.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objects)+1)
	for i, obj := range objects {
		offsets[i+1] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", i+1, obj)
	}

	xrefStart := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n", len(objects)+1)
	buf.WriteString("0000000000 65535 f \n")
	for i := 1; i <= len(objects); i++ {
		fmt.Fprintf(&buf, "%010d 00000 n \n", offsets[i])
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF", len(objects)+1, xrefStart)

	return []byte(buf.String())
}

func escapePDFString(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "(", "\\(")
	s = strings.ReplaceAll(s, ")", "\\)")
	return s
}

func writeTempPDF(t *testing.T, texts []string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "sample.pdf")
	if err := os.WriteFile(path, buildTestPDF(texts), 0o600); err != nil {
		t.Fatalf("ghi file PDF test: %v", err)
	}
	return path
}

func TestParsePDF_MultiPage(t *testing.T) {
	path := writeTempPDF(t, []string{"Trang mot", "Trang hai", "Trang ba"})

	pages, err := ParsePDF(path)
	if err != nil {
		t.Fatalf("ParsePDF trả lỗi không mong đợi: %v", err)
	}

	if len(pages) != 3 {
		t.Fatalf("muốn 3 trang, nhận %d", len(pages))
	}

	want := []string{"Trang mot", "Trang hai", "Trang ba"}
	for i, p := range pages {
		if p.Number != i+1 {
			t.Errorf("trang %d: muốn Number=%d, nhận %d", i, i+1, p.Number)
		}
		if !strings.Contains(p.Text, want[i]) {
			t.Errorf("trang %d: muốn text chứa %q, nhận %q", i, want[i], p.Text)
		}
	}
}

func TestParsePDF_SinglePage(t *testing.T) {
	path := writeTempPDF(t, []string{"Noi dung duy nhat"})

	pages, err := ParsePDF(path)
	if err != nil {
		t.Fatalf("ParsePDF trả lỗi không mong đợi: %v", err)
	}
	if len(pages) != 1 {
		t.Fatalf("muốn 1 trang, nhận %d", len(pages))
	}
	if pages[0].Number != 1 {
		t.Errorf("muốn Number=1, nhận %d", pages[0].Number)
	}
	if !strings.Contains(pages[0].Text, "Noi dung duy nhat") {
		t.Errorf("text không chứa nội dung mong đợi, nhận %q", pages[0].Text)
	}
}

func TestParsePDF_FileNotFound(t *testing.T) {
	_, err := ParsePDF("/khong-ton-tai/khong-co-that.pdf")
	if err == nil {
		t.Fatal("muốn có lỗi khi file không tồn tại, nhận nil")
	}
}

func TestParsePDF_InvalidFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "khong-phai-pdf.txt")
	if err := os.WriteFile(path, []byte("day khong phai la file pdf"), 0o600); err != nil {
		t.Fatalf("ghi file test: %v", err)
	}

	_, err := ParsePDF(path)
	if err == nil {
		t.Fatal("muốn có lỗi khi file không phải PDF hợp lệ, nhận nil")
	}
}
