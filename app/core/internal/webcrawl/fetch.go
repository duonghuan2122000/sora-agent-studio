package webcrawl

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"time"
)

const (
	fetchTimeout = 10 * time.Second
	// shortcut: 5MB đủ cho hầu hết trang bài viết/blog; trang quá lớn sẽ báo lỗi thay vì đọc hết.
	maxBodySize = 5 * 1024 * 1024

	// userAgent giống trình duyệt thật (K-07) — nhiều site chặn thẳng User-Agent mặc định của Go
	// ("Go-http-client/1.1") bằng 403, dù không có logic chống bot nào khác.
	userAgent      = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0 Safari/537.36"
	acceptHeader   = "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8"
	acceptLanguage = "vi,en;q=0.9"
)

// FetchResult là nội dung thô tải về từ một URL.
type FetchResult struct {
	StatusCode int
	Body       []byte
}

var errBlockedAddr = errors.New("webcrawl: địa chỉ mạng nội bộ bị chặn")

// isBlockedIP báo IP thuộc dải loopback/private/link-local — không cho fetcher kết nối tới,
// để tránh request từ app desktop chạm vào mạng nội bộ của chính máy người dùng (SSRF).
func isBlockedIP(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified()
}

// safeDialContext resolve DNS thủ công rồi chặn các IP nội bộ trước khi dial, áp dụng cho cả
// request gốc lẫn mỗi request sau redirect (Transport gọi lại DialContext mỗi lần dial mới).
func safeDialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	if len(ips) == 0 {
		return nil, fmt.Errorf("webcrawl: không resolve được host %q", host)
	}
	for _, ip := range ips {
		if isBlockedIP(ip.IP) {
			return nil, errBlockedAddr
		}
	}
	dialer := &net.Dialer{}
	// Dial thẳng theo IP đã kiểm tra (không resolve lại theo hostname) để tránh DNS rebinding.
	return dialer.DialContext(ctx, network, net.JoinHostPort(ips[0].IP.String(), port))
}

var fetchClient = &http.Client{
	Timeout: fetchTimeout,
	Transport: &http.Transport{
		DialContext: safeDialContext,
	},
}

// Fetch tải nội dung HTML thô của rawURL, chặn SSRF và giới hạn kích thước/thời gian.
func Fetch(ctx context.Context, rawURL string) (FetchResult, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return FetchResult{}, fmt.Errorf("webcrawl: URL không hợp lệ: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return FetchResult{}, fmt.Errorf("webcrawl: chỉ hỗ trợ scheme http/https, nhận được %q", parsed.Scheme)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return FetchResult{}, fmt.Errorf("webcrawl: dựng request thất bại: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", acceptHeader)
	req.Header.Set("Accept-Language", acceptLanguage)

	resp, err := fetchClient.Do(req)
	if err != nil {
		return FetchResult{}, fmt.Errorf("webcrawl: tải trang thất bại: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	limited := io.LimitReader(resp.Body, maxBodySize+1)
	body, err := io.ReadAll(limited)
	if err != nil {
		return FetchResult{}, fmt.Errorf("webcrawl: đọc nội dung thất bại: %w", err)
	}
	if len(body) > maxBodySize {
		return FetchResult{}, fmt.Errorf("webcrawl: nội dung trang vượt quá giới hạn %d byte", maxBodySize)
	}

	return FetchResult{StatusCode: resp.StatusCode, Body: body}, nil
}
