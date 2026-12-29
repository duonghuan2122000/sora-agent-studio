package webcrawl

import "testing"

func TestExtractURL_UrlGiuaCau(t *testing.T) {
	url, ok := ExtractURL("Tóm tắt nội dung trang https://example.com/blog/post-1 giúp tôi")
	if !ok || url != "https://example.com/blog/post-1" {
		t.Fatalf("got (%q, %v)", url, ok)
	}
}

func TestExtractURL_KhongCoUrl(t *testing.T) {
	cases := []string{
		"Xin chào, hôm nay thế nào?",
		"Xem trang example.com giúp tôi",
		"Liên hệ qua email abc@example.com nhé",
		"Tải file ftp://example.com/data.zip",
	}
	for _, c := range cases {
		if url, ok := ExtractURL(c); ok {
			t.Fatalf("input %q: expected no URL, got %q", c, url)
		}
	}
}

func TestExtractURL_NhieuUrl_LayCaiDau(t *testing.T) {
	url, ok := ExtractURL("So sánh https://a.example.com và https://b.example.com giúp tôi")
	if !ok || url != "https://a.example.com" {
		t.Fatalf("got (%q, %v)", url, ok)
	}
}

func TestExtractURL_DauCauCuoiCau(t *testing.T) {
	url, ok := ExtractURL("Xem trang https://example.com/page.")
	if !ok || url != "https://example.com/page" {
		t.Fatalf("got (%q, %v)", url, ok)
	}
}

func TestExtractURL_TrongNgoac(t *testing.T) {
	url, ok := ExtractURL(`Xem trang này (https://example.com/page) nhé`)
	if !ok || url != "https://example.com/page" {
		t.Fatalf("got (%q, %v)", url, ok)
	}
}

func TestExtractURL_TrongNgoacKep(t *testing.T) {
	url, ok := ExtractURL(`Xem trang "https://example.com/page" nhé`)
	if !ok || url != "https://example.com/page" {
		t.Fatalf("got (%q, %v)", url, ok)
	}
}
