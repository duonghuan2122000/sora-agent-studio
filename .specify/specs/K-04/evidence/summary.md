# Bằng chứng: K-04 — Cache nội dung đã crawl theo URL (TTL)

## File thêm

- `app/core/database/migrations/0009_web_pages.sql` — bảng `web_pages(url PK, title, md_content, fetched_at)`.
- `app/core/internal/webcrawl/repository.go` — `Repository.GetOrCrawl(url, ttl, crawl func() (string, string, error)) (title, md string, err error)`: đọc cache, nếu còn trong `ttl` (so `nowFunc().Sub(fetchedAt)`) trả cache; nếu không gọi `crawl()`, lỗi thì trả thẳng lỗi (không ghi cache), thành công thì `INSERT OR REPLACE` rồi trả kết quả mới. `var nowFunc = time.Now` test-swappable (giống pattern `internal/files`).
- `app/core/internal/webcrawl/repository_test.go` — 4 test, DB SQLite in-memory + `database.Migrate` (giống pattern `internal/files`).

## T003 — test case

```
TestGetOrCrawl_LanDauGhiCache          — crawl lần đầu → ghi đúng cache, calls=1
TestGetOrCrawl_TrongTTL_KhongCrawlLai  — gọi lại ngay trong TTL → đọc cache, calls vẫn =1
TestGetOrCrawl_HetTTL_CrawlLai         — giả lập thời gian qua nowFunc vượt TTL → crawl lại, calls=2
TestGetOrCrawl_CrawlLoi_KhongGhiCache  — crawl lỗi → lỗi trả về đúng, không ghi cache (gọi lại sau đó vẫn crawl mới, calls=1 cho lần thành công)
```

Kết quả: `go test -tags gtk3 ./internal/webcrawl/... -v` → 19/19 PASS (gồm K-01/K-02/K-03 cũ).

## T004 — toàn bộ `app/core`

```
go build -tags gtk3 ./...   → không lỗi
go test -tags gtk3 ./...    → toàn bộ package PASS, migration 0009 chạy đúng qua internal/database (test runner chung)
go vet -tags gtk3 ./...     → không lỗi
golangci-lint run --build-tags gtk3 ./internal/webcrawl/...  → 0 issues
```

**SC-001/SC-002/SC-003 đạt**.

## FR → kết quả

- FR-001 (lưu cache theo URL kèm thời điểm): `TestGetOrCrawl_LanDauGhiCache`.
- FR-002 (trả cache trong TTL, không crawl lại): `TestGetOrCrawl_TrongTTL_KhongCrawlLai`.
- FR-003 (hết TTL crawl lại, cập nhật cache): `TestGetOrCrawl_HetTTL_CrawlLai`.
- FR-004 (crawl lỗi không ghi cache): `TestGetOrCrawl_CrawlLoi_KhongGhiCache`.
