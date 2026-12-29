# Kế hoạch triển khai: K-04 — Cache nội dung đã crawl theo URL (TTL)

## File sẽ thêm/sửa

- `app/core/database/migrations/0009_web_pages.sql` (mới) — `CREATE TABLE IF NOT EXISTS web_pages (url TEXT PRIMARY KEY, title TEXT NOT NULL, md_content TEXT NOT NULL, fetched_at TEXT NOT NULL DEFAULT (datetime('now')))`.
- `app/core/internal/webcrawl/repository.go` (mới) — `type Repository struct{ db *sql.DB }`, `New(db *sql.DB) *Repository`, `var nowFunc = time.Now` (pattern giống `internal/files`), `GetOrCrawl(url string, ttl time.Duration, crawl func() (title, md string, err error)) (title, md string, err error)`: đọc cache (`getCached`), nếu còn hạn (`nowFunc().Sub(fetchedAt) < ttl`) trả cache; nếu không, gọi `crawl()`, nếu lỗi trả lỗi (không ghi cache), nếu thành công `upsert` (INSERT OR REPLACE) rồi trả kết quả mới.
- `app/core/internal/webcrawl/repository_test.go` (mới) — test SC-001/SC-002/FR-004 bằng SQLite in-memory + đếm số lần gọi `crawl`.
- `.specify/specs/K-04/evidence/summary.md`.

## Quyết định kỹ thuật chính

1. Tái dùng đúng pattern `internal/files.Repository.GetOrConvert` (callback-based cache-or-compute) và `var nowFunc = time.Now` (test-swappable) — nhất quán codebase, không phát minh cách mới.
2. Khoá cache theo `url` (PRIMARY KEY TEXT) thay vì ID tự tăng — đơn giản, tra cứu trực tiếp theo URL không cần bước tra ID trước.
3. `INSERT OR REPLACE` khi upsert — ghi đè cache cũ (nếu có) bằng kết quả crawl mới, đơn giản hơn so với UPDATE/INSERT riêng.

## Rủi ro / điểm cần chú ý

- Không giới hạn số lượng bản ghi `web_pages`/dọn cache cũ — chấp nhận được ở phạm vi K-04 (ghi trong spec "Ngoài phạm vi"), có thể bổ sung sau nếu bảng phình to.
