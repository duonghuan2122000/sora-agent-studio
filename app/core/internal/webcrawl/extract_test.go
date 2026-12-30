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

// TestExtractMarkdown_KhongBiSidebarDanhLua (K-09): sidebar dạng danh sách link (bọc trong
// <article>, trông giống nội dung chính) không được chọn làm root thay cho div chứa bài viết thật.
func TestExtractMarkdown_KhongBiSidebarDanhLua(t *testing.T) {
	htmlSrc := `<html><body>
<article>
<ul>
<li><a href="#">Liên kết điều hướng 1</a></li>
<li><a href="#">Liên kết điều hướng 2</a></li>
<li><a href="#">Liên kết điều hướng 3</a></li>
</ul>
</article>
<div>
<p>Đây là đoạn văn thật rất dài về chủ đề chính của bài viết, chứa nhiều thông tin hữu ích mà người đọc thật sự cần biết khi tìm kiếm thông tin trên mạng.</p>
<p>Đoạn văn thứ hai tiếp tục trình bày chi tiết hơn về chủ đề, với nhiều câu dài để đảm bảo nội dung thật vượt trội điểm số so với sidebar toàn liên kết ngắn ở trên.</p>
</div>
</body></html>`

	_, md, err := ExtractMarkdown(htmlSrc)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(md, "Liên kết điều hướng") {
		t.Fatalf("bị sidebar đánh lừa, markdown lẫn link điều hướng: %q", md)
	}
	if !strings.Contains(md, "Đây là đoạn văn thật") || !strings.Contains(md, "Đoạn văn thứ hai") {
		t.Fatalf("thiếu nội dung bài viết thật: %q", md)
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
