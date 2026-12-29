package webcrawl

import (
	"database/sql"
	"fmt"
	"time"
)

// nowFunc test-swappable (pattern giống internal/files) để giả lập thời gian khi test TTL.
var nowFunc = time.Now

// Repository quản lý cache nội dung đã crawl (bảng web_pages).
type Repository struct {
	db *sql.DB
}

// New tạo Repository mới dùng db đã migrate.
func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// GetOrCrawl trả về (title, markdown) đã cache cho url nếu còn trong ttl; nếu chưa có cache
// hoặc cache đã hết hạn, gọi crawl() để lấy nội dung mới, lưu cache rồi trả về (K-04).
// crawl lỗi thì không ghi/đổi cache, trả thẳng lỗi đó.
func (r *Repository) GetOrCrawl(url string, ttl time.Duration, crawl func() (string, string, error)) (string, string, error) {
	title, md, fetchedAt, ok, err := r.getCached(url)
	if err != nil {
		return "", "", err
	}
	if ok && nowFunc().Sub(fetchedAt) < ttl {
		return title, md, nil
	}

	title, md, err = crawl()
	if err != nil {
		return "", "", err
	}

	if err := r.upsert(url, title, md); err != nil {
		return "", "", err
	}
	return title, md, nil
}

func (r *Repository) getCached(url string) (title, md string, fetchedAt time.Time, ok bool, err error) {
	var fetchedAtStr string
	row := r.db.QueryRow(`SELECT title, md_content, fetched_at FROM web_pages WHERE url = ?`, url)
	err = row.Scan(&title, &md, &fetchedAtStr)
	if err == sql.ErrNoRows {
		return "", "", time.Time{}, false, nil
	}
	if err != nil {
		return "", "", time.Time{}, false, fmt.Errorf("webcrawl: đọc cache url=%q: %w", url, err)
	}
	fetchedAt, err = time.Parse(time.RFC3339, fetchedAtStr)
	if err != nil {
		return "", "", time.Time{}, false, fmt.Errorf("webcrawl: parse fetched_at url=%q: %w", url, err)
	}
	return title, md, fetchedAt, true, nil
}

func (r *Repository) upsert(url, title, md string) error {
	_, err := r.db.Exec(`
		INSERT OR REPLACE INTO web_pages (url, title, md_content, fetched_at) VALUES (?, ?, ?, ?)
	`, url, title, md, nowFunc().Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("webcrawl: ghi cache url=%q: %w", url, err)
	}
	return nil
}
