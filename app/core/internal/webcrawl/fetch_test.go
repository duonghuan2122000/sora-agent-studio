package webcrawl

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// withPlainClient tạm thay fetchClient bằng bản không chặn SSRF (dial thẳng) để test riêng hành vi
// đọc nội dung/giới hạn kích thước qua httptest.Server (luôn chạy trên loopback). Việc chặn SSRF
// được test riêng ở TestFetch_ChanLoopback bằng chính fetchClient thật.
func withPlainClient(t *testing.T) {
	t.Helper()
	old := fetchClient
	fetchClient = &http.Client{Timeout: fetchTimeout}
	t.Cleanup(func() { fetchClient = old })
}

func TestFetch_ThanhCong(t *testing.T) {
	withPlainClient(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("<html><body>hello</body></html>"))
	}))
	defer srv.Close()

	result, err := Fetch(context.Background(), srv.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.StatusCode != 200 || !strings.Contains(string(result.Body), "hello") {
		t.Fatalf("got %+v", result)
	}
}

// TestFetch_GuiHeaderGiongTrinhDuyet (K-07): request crawl phải mang User-Agent/Accept/
// Accept-Language giống trình duyệt thật, không phải mặc định "Go-http-client/..." của Go.
func TestFetch_GuiHeaderGiongTrinhDuyet(t *testing.T) {
	withPlainClient(t)
	var gotUA, gotAccept, gotLang string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		gotAccept = r.Header.Get("Accept")
		gotLang = r.Header.Get("Accept-Language")
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	if _, err := Fetch(context.Background(), srv.URL); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotUA == "" || strings.Contains(gotUA, "Go-http-client") {
		t.Fatalf("User-Agent phải giống trình duyệt thật, got %q", gotUA)
	}
	if gotAccept == "" {
		t.Fatalf("thiếu header Accept")
	}
	if gotLang == "" {
		t.Fatalf("thiếu header Accept-Language")
	}
}

func TestFetch_VuotGioiHanKichThuoc(t *testing.T) {
	withPlainClient(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(make([]byte, maxBodySize+1024))
	}))
	defer srv.Close()

	_, err := Fetch(context.Background(), srv.URL)
	if err == nil {
		t.Fatal("expected error for oversized body, got nil")
	}
}

func TestFetch_SchemeSai(t *testing.T) {
	_, err := Fetch(context.Background(), "ftp://example.com/data.zip")
	if err == nil {
		t.Fatal("expected error for non-http(s) scheme, got nil")
	}
}

func TestFetch_ChanLoopback(t *testing.T) {
	// fetchClient thật (có safeDialContext) — httptest.Server luôn ở 127.0.0.1 (loopback).
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("khong duoc toi day"))
	}))
	defer srv.Close()

	_, err := Fetch(context.Background(), srv.URL)
	if err == nil {
		t.Fatal("expected loopback request to be blocked, got nil error")
	}
}

func TestIsBlockedIP(t *testing.T) {
	blocked := []string{"127.0.0.1", "10.0.0.1", "192.168.1.1", "169.254.1.1", "::1", "0.0.0.0"}
	for _, s := range blocked {
		if !isBlockedIP(net.ParseIP(s)) {
			t.Fatalf("expected %q to be blocked", s)
		}
	}
	allowed := []string{"8.8.8.8", "1.1.1.1"}
	for _, s := range allowed {
		if isBlockedIP(net.ParseIP(s)) {
			t.Fatalf("expected %q to be allowed", s)
		}
	}
}
