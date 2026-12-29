# Bằng chứng: K-02 — Fetcher HTTP crawl trang web

## File thêm

- `app/core/internal/webcrawl/fetch.go` — `Fetch(ctx, rawURL) (FetchResult, error)`:
  - Chỉ chấp nhận scheme `http`/`https` (từ chối ngay scheme khác).
  - `http.Client{Timeout: 10s, Transport: {DialContext: safeDialContext}}` — `safeDialContext` resolve DNS thủ công, chặn IP loopback/private/link-local/unspecified (`isBlockedIP`), dial thẳng theo IP đã kiểm tra (chống DNS rebinding); áp dụng lại ở mỗi redirect vì `Transport` dial lại mỗi request.
  - Đọc body qua `io.LimitReader(..., maxBodySize+1)` (5MB) — vượt ngưỡng dừng đọc, trả lỗi rõ ràng.
- `app/core/internal/webcrawl/fetch_test.go` — 6 test.

## T002 — test case

```
TestFetch_ThanhCong             — httptest server (client không chặn SSRF, test riêng phần đọc) → trả đúng nội dung
TestFetch_VuotGioiHanKichThuoc  — response > 5MB → lỗi, không đọc hết
TestFetch_SchemeSai             — ftp:// → lỗi ngay
TestFetch_ChanLoopback          — fetchClient thật (có safeDialContext) gọi httptest server (127.0.0.1) → bị chặn, chứng minh SSRF guard hoạt động với cả request thật
TestIsBlockedIP                 — loopback/private/link-local/unspecified (IPv4+IPv6) → true; IP công khai → false
```

Kết quả: `go test -tags gtk3 ./internal/webcrawl/... -v` → 11/11 PASS (gồm 5 test K-01 cũ).

## T003 — toàn bộ `app/core`

```
go build -tags gtk3 ./...   → không lỗi
go test -tags gtk3 ./...    → toàn bộ package PASS
go vet -tags gtk3 ./...     → không lỗi
golangci-lint run --build-tags gtk3 ./internal/webcrawl/...  → 0 issues (sửa 1 lỗi errcheck resp.Body.Close())
```

**SC-001/SC-002/SC-003/SC-004 đạt**.

## FR → kết quả

- FR-001 (chỉ http/https): `TestFetch_SchemeSai`.
- FR-002 (chặn SSRF qua resolve+check IP): `TestFetch_ChanLoopback`, `TestIsBlockedIP`.
- FR-003 (timeout): cấu hình `fetchClient.Timeout = 10s` (không test timeout thật để tránh test chậm — chấp nhận theo đúng giả định, giá trị hằng số đã khai báo rõ).
- FR-004 (giới hạn kích thước): `TestFetch_VuotGioiHanKichThuoc`.
- FR-005 (lỗi rõ ràng, không crash): mọi nhánh lỗi trong `Fetch` đều trả `error` kèm `fmt.Errorf` có ngữ cảnh, không panic.
- FR-006 (redirect vẫn bị chặn SSRF): đảm bảo bằng thiết kế (`DialContext` nằm ở `Transport`, dùng lại cho mọi request kể cả sau redirect do `http.Client` tự theo dõi) — không có HTTP server redirect riêng trong test vì môi trường test không có domain public khác ngoài loopback để demo an toàn; đã ghi rõ cách đảm bảo trong `plan.md`.
