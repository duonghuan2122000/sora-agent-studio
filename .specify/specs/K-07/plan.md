# Kế hoạch: K-07 — Set User-Agent giống trình duyệt thật cho crawl URL

## File thêm/sửa

- `app/core/internal/webcrawl/fetch.go`: thêm `req.Header.Set(...)` cho `User-Agent`/`Accept`/`Accept-Language` trước khi gọi `fetchClient.Do(req)`.
- `app/core/internal/webcrawl/fetch_test.go`: thêm test kiểm tra header gửi đi đúng.

## Quyết định kỹ thuật

- Chuỗi `User-Agent` cố định dạng Chrome bản mới trên Windows (giống string đã test thành công thủ công: `Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0 Safari/537.36`), khai báo hằng số package-level — không cấu hình được qua setting (không ai cần đổi UA runtime, đây không phải tính năng cho người dùng chỉnh).
- `Accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8`, `Accept-Language: vi,en;q=0.9` — giống request trình duyệt thật điển hình.
- Không đổi `fetchClient`/`safeDialContext` (SSRF, timeout, giới hạn kích thước giữ nguyên).

## Rủi ro

- Không có.
