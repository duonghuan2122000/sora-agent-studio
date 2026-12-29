-- 0009_web_pages.sql
-- Cache nội dung đã crawl theo URL, có TTL áp dụng ở tầng ứng dụng (K-04).
CREATE TABLE IF NOT EXISTS web_pages (
    url        TEXT PRIMARY KEY,
    title      TEXT NOT NULL,
    md_content TEXT NOT NULL,
    fetched_at TEXT NOT NULL DEFAULT (datetime('now'))
);
