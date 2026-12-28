-- 0006_file_conversions.sql
-- Cache kết quả convert file sang Markdown theo file_id (D-04).
CREATE TABLE IF NOT EXISTS file_conversions (
    file_id      INTEGER PRIMARY KEY REFERENCES files(id),
    md_content   TEXT NOT NULL,
    converted_at TEXT NOT NULL DEFAULT (datetime('now'))
);
