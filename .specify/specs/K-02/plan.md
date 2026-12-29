# Kế hoạch triển khai: K-02 — Fetcher HTTP crawl trang web

## File sẽ thêm/sửa

- `app/core/internal/webcrawl/fetch.go` (mới) — `Fetch(ctx context.Context, rawURL string) (FetchResult, error)`:
  - `FetchResult{StatusCode int; Body []byte}`.
  - Validate scheme `http`/`https` (FR-001), từ chối khác.
  - `http.Client{Timeout: fetchTimeout, CheckRedirect: ...}` với `Transport.DialContext` tuỳ chỉnh: resolve DNS thủ công (`net.DefaultResolver.LookupIPAddr`), kiểm tra từng IP trả về không thuộc loopback/private/link-local (`net.IP.IsLoopback/IsPrivate/IsLinkLocalUnicast/IsLinkLocalMulticast`) trước khi dial — áp dụng cho cả lần gọi đầu và mỗi lần redirect (vì `DialContext` được gọi lại ở mỗi request mới do `http.Client` tự theo dõi redirect).
  - Đọc body qua `io.LimitReader(resp.Body, maxBodySize+1)`; nếu đọc được `maxBodySize+1` byte → dừng, trả lỗi vượt giới hạn (FR-004).
  - Hằng số `fetchTimeout = 10 * time.Second`, `maxBodySize = 5 * 1024 * 1024` (5MB) khai báo ở đầu file.
- `app/core/internal/webcrawl/fetch_test.go` (mới) — `httptest.Server` cho case thành công/vượt kích thước; test chặn SSRF bằng cách tự gọi hàm kiểm tra IP (không cần DNS thật) + test reject scheme sai.
- `.specify/specs/K-02/evidence/summary.md`.

## Quyết định kỹ thuật chính

1. Chặn SSRF bằng `DialContext` tuỳ chỉnh thay vì chỉ check URL string — vì domain có thể resolve ra IP nội bộ dù chuỗi URL trông "bình thường"; dial theo IP đã kiểm tra (không dial lại theo hostname) để tránh TOCTOU (DNS rebinding).
2. Dùng `net.IP.IsLoopback()`, `IsPrivate()`, `IsLinkLocalUnicast()`, `IsLinkLocalMulticast()` (stdlib `net`, Go ≥1.17) — không thêm dependency.
3. `CheckRedirect` mặc định của `http.Client` đã dùng lại `Transport` nên `DialContext` tự áp dụng lại cho request redirect — không cần code riêng cho FR-006, chỉ cần test xác nhận.

## Rủi ro / điểm cần chú ý

- Không chặn được mọi dải IP nội bộ đặc biệt (ví dụ dải CGNAT `100.64.0.0/10`) — chấp nhận được ở phạm vi K-02 vì `IsPrivate`/`IsLoopback`/`IsLinkLocal*` đã phủ các dải phổ biến nhất (RFC 1918, loopback, link-local); mở rộng thêm dải nếu phát sinh nhu cầu, ghi `shortcut:` trong code.
