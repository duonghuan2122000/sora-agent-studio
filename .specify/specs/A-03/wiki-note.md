# wiki-note — A-03

Đã làm: migration `chunks`/`embeddings` + client/repository sinh & lưu embedding cho
chunk `.md` (A-02), gọi API embedding qua kết nối model đã cấu hình (làn S).

File code chính:
- `app/core/database/migrations/0007_chunks_embeddings.sql`
- `app/core/internal/embedding/embedding.go` (+ `embedding_test.go`)

Quyết định/quy tắc mới:
- Bảng `chunks(file_id FK, chunk_index, heading, content)`, `embeddings(chunk_id FK
  UNIQUE, model_id, vector TEXT JSON float64)` — vector lưu JSON text, chưa dùng
  extension vector SQLite (A-04 đọc lại, tính cosine similarity trong Go).
- `embedding.Repository`: `SaveChunks` (lưu chunk gắn file), `FetchEmbeddings`/
  `GenerateAndSave` (gọi `POST {baseUrl}/embeddings` kiểu OpenAI-compatible, cùng cách
  set header xác thực như `connections.buildModelsRequest`; map embedding theo field
  `index` trong response, không giả định thứ tự response = thứ tự input).
- Chưa thêm IPC — A-03 chỉ là package nội bộ, hạng mục tích hợp sau (F/A khác) sẽ gọi.

Trang wiki nên cập nhật: `wiki/pages/kien-truc-ky-thuat.md` (thêm package
`internal/embedding`, bảng `chunks`/`embeddings` vào mục SQLite/migration);
`wiki/pages/lo-trinh-va-lan.md` (A-03 chuyển trạng thái, A-04 nay đã đủ phụ thuộc).
