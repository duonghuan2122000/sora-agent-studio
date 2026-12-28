-- 0002_model_connections.sql
-- Bảng lưu các kết nối tới model provider (base URL, API key, model mặc định...).
-- QUYẾT ĐỊNH BẢO MẬT: api_key lưu plaintext trong SQLite local (DB chỉ nằm trên máy
-- người dùng, chưa có cơ chế đồng bộ). TODO (hạng mục sau): mã hoá api_key tại rest
-- (vd AES-GCM với key lưu OS keychain) trước khi phát hành bản chính thức.
CREATE TABLE IF NOT EXISTS model_connections (
    id                INTEGER PRIMARY KEY AUTOINCREMENT,
    name              TEXT NOT NULL,
    base_url          TEXT NOT NULL,
    api_key           TEXT NOT NULL DEFAULT '',
    default_model_id  TEXT NOT NULL DEFAULT '',
    auth_header       TEXT NOT NULL DEFAULT 'Authorization',
    is_default        INTEGER NOT NULL DEFAULT 0,
    created_at        TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at        TEXT NOT NULL DEFAULT (datetime('now'))
);

-- Đảm bảo tại một thời điểm chỉ có tối đa 1 kết nối là mặc định.
CREATE UNIQUE INDEX IF NOT EXISTS idx_model_connections_single_default
    ON model_connections (is_default)
    WHERE is_default = 1;
