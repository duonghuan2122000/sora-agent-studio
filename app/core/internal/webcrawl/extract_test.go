package webcrawl

import (
	"strings"
	"testing"
)

func TestExtractMarkdown_BoNavFooterScriptStyle(t *testing.T) {
	htmlSrc := `<html><head><title>Bài viết mẫu</title><style>.a{color:red}</style></head>
<body>
<nav>Trang chủ | Giới thiệu</nav>
<script>alert('x')</script>
<article>
<h1>Tiêu đề chính</h1>
<p>Đoạn văn nội dung chính.</p>
<ul><li>Mục 1</li><li>Mục 2</li></ul>
</article>
<footer>Bản quyền 2026</footer>
</body></html>`

	title, md, err := ExtractMarkdown(htmlSrc)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if title != "Bài viết mẫu" {
		t.Fatalf("title = %q", title)
	}
	if strings.Contains(md, "Trang chủ") || strings.Contains(md, "Bản quyền") || strings.Contains(md, "alert") || strings.Contains(md, "color:red") {
		t.Fatalf("markdown vẫn còn nội dung rác: %q", md)
	}
	if strings.Contains(md, "<") || strings.Contains(md, ">") {
		t.Fatalf("markdown còn thẻ HTML thô: %q", md)
	}
	if !strings.Contains(md, "# Tiêu đề chính") {
		t.Fatalf("thiếu heading: %q", md)
	}
	if !strings.Contains(md, "Đoạn văn nội dung chính.") {
		t.Fatalf("thiếu đoạn văn: %q", md)
	}
	if !strings.Contains(md, "- Mục 1") || !strings.Contains(md, "- Mục 2") {
		t.Fatalf("thiếu danh sách: %q", md)
	}
}

func TestExtractMarkdown_KhongCoTitle(t *testing.T) {
	title, _, err := ExtractMarkdown(`<html><body><p>chỉ có đoạn văn</p></body></html>`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if title != "" {
		t.Fatalf("expected empty title, got %q", title)
	}
}

func TestExtractMarkdown_KhongCoCauTrucRoRang(t *testing.T) {
	_, md, err := ExtractMarkdown(`<p>Đoạn 1</p><p>Đoạn 2</p>`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(md, "Đoạn 1") || !strings.Contains(md, "Đoạn 2") {
		t.Fatalf("thiếu nội dung khi không có body/main/article rõ ràng: %q", md)
	}
}

func TestExtractMarkdown_RongKhongCrash(t *testing.T) {
	title, md, err := ExtractMarkdown("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if title != "" || md != "" {
		t.Fatalf("expected empty result, got title=%q md=%q", title, md)
	}
}
