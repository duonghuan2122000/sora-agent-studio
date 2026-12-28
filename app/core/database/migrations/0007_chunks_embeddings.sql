-- 0007_chunks_embeddings.sql
-- Bảng lưu chunk nội dung .md (A-02) gắn với file gốc, và embedding tương ứng (A-03).
CREATE TABLE IF NOT EXISTS chunks (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    file_id     INTEGER NOT NULL REFERENCES files(id) ON DELETE CASCADE,
    chunk_index INTEGER NOT NULL,
    heading     TEXT NOT NULL DEFAULT '',
    content     TEXT NOT NULL,
    created_at  TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE INDEX IF NOT EXISTS idx_chunks_file_id ON chunks (file_id);

-- Mỗi chunk tối đa 1 embedding hiện hành (UNIQUE chunk_id). vector lưu dạng TEXT
-- (JSON array float64) vì chưa dùng extension vector của SQLite; đủ để A-04 đọc
-- lại và tính cosine similarity trong Go.
CREATE TABLE IF NOT EXISTS embeddings (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    chunk_id    INTEGER NOT NULL UNIQUE REFERENCES chunks(id) ON DELETE CASCADE,
    model_id    TEXT NOT NULL,
    vector      TEXT NOT NULL,
    created_at  TEXT NOT NULL DEFAULT (datetime('now'))
);
