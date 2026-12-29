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
