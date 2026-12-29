package webcrawl

import (
	"database/sql"
	"testing"
	"time"

	"sora-agent-studio/core/internal/database"
)

func newTestRepo(t *testing.T) *Repository {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("mở db test: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate db test: %v", err)
	}
	return New(db)
}

func TestGetOrCrawl_LanDauGhiCache(t *testing.T) {
	repo := newTestRepo(t)
	calls := 0
	crawl := func() (string, string, error) {
		calls++
		return "Tiêu đề", "nội dung", nil
	}

	title, md, err := repo.GetOrCrawl("https://example.com", time.Hour, crawl)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if title != "Tiêu đề" || md != "nội dung" || calls != 1 {
		t.Fatalf("got title=%q md=%q calls=%d", title, md, calls)
	}
}

func TestGetOrCrawl_TrongTTL_KhongCrawlLai(t *testing.T) {
	repo := newTestRepo(t)
	calls := 0
	crawl := func() (string, string, error) {
		calls++
		return "Tiêu đề", "nội dung", nil
	}

	if _, _, err := repo.GetOrCrawl("https://example.com", time.Hour, crawl); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	title, md, err := repo.GetOrCrawl("https://example.com", time.Hour, crawl)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if title != "Tiêu đề" || md != "nội dung" || calls != 1 {
		t.Fatalf("expected cache hit (calls=1), got calls=%d", calls)
	}
}

func TestGetOrCrawl_HetTTL_CrawlLai(t *testing.T) {
	repo := newTestRepo(t)
	origNow := nowFunc
	defer func() { nowFunc = origNow }()
	nowFunc = func() time.Time { return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) }

	calls := 0
	crawl := func() (string, string, error) {
		calls++
		return "Tiêu đề", "nội dung", nil
	}
	if _, _, err := repo.GetOrCrawl("https://example.com", time.Hour, crawl); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	nowFunc = func() time.Time { return time.Date(2026, 1, 1, 2, 0, 0, 0, time.UTC) }
	if _, _, err := repo.GetOrCrawl("https://example.com", time.Hour, crawl); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if calls != 2 {
		t.Fatalf("expected crawl lại sau khi hết TTL (calls=2), got calls=%d", calls)
	}
}

func TestGetOrCrawl_CrawlLoi_KhongGhiCache(t *testing.T) {
	repo := newTestRepo(t)
	wantErr := sql.ErrNoRows
	crawl := func() (string, string, error) {
		return "", "", wantErr
	}

	_, _, err := repo.GetOrCrawl("https://example.com", time.Hour, crawl)
	if err != wantErr {
		t.Fatalf("expected crawl error to propagate, got %v", err)
	}

	calls := 0
	okCrawl := func() (string, string, error) {
		calls++
		return "Tiêu đề", "nội dung", nil
	}
	if _, _, err := repo.GetOrCrawl("https://example.com", time.Hour, okCrawl); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if calls != 1 {
		t.Fatalf("expected no cache was written on previous error, got calls=%d", calls)
	}
}
