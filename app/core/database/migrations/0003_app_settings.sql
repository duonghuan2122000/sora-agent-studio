-- 0003_app_settings.sql
-- Bảng key/value dùng chung cho các cài đặt đơn giản của app (vd system_prompt,
-- user_prompt_default). Seed giá trị mặc định cho system_prompt khi DB rỗng.
CREATE TABLE IF NOT EXISTS app_settings (
    key        TEXT PRIMARY KEY,
    value      TEXT NOT NULL DEFAULT '',
    updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);

INSERT OR IGNORE INTO app_settings (key, value) VALUES (
    'system_prompt',
    'Bạn là trợ lý AI của Sora Agent Studio. Nhiệm vụ của bạn là giúp người dùng đọc, chuyển đổi (sang Markdown) và phân tích nội dung từ file PDF, Word, Excel, rồi trả lời câu hỏi dựa trên nội dung đó một cách chính xác, ngắn gọn, có trích dẫn nguồn khi phù hợp. Nếu không chắc hoặc thiếu dữ liệu, hãy nói rõ thay vì suy đoán.'
);
