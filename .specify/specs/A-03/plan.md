# plan.md — A-03

File thêm/sửa:
- `app/core/database/migrations/0007_chunks_embeddings.sql` (bảng mới `chunks`, `embeddings`)
- `app/core/internal/embedding/embedding.go` (package mới `embedding`)
- `app/core/internal/embedding/embedding_test.go`

Quyết định kỹ thuật:
- Bảng `chunks`: `id, file_id (FK files.id), chunk_index, heading, content, created_at`
  — lưu kết quả `analysis.ChunkMarkdown` (A-02) gắn với file gốc.
- Bảng `embeddings`: `id, chunk_id (FK chunks.id, UNIQUE), model_id, vector (TEXT, JSON
  array float64), created_at` — mỗi chunk tối đa 1 embedding hiện hành (UNIQUE chunk_id);
  lưu vector dạng JSON text vì chưa dùng extension vector của SQLite, đủ cho A-04 đọc lại
  và tính cosine similarity trong Go.
- `embedding.Client` gọi `POST {baseUrl}/embeddings` (chuẩn OpenAI-compatible, body
  `{model, input: []string}`) dùng cùng cách set header xác thực như
  `connections.buildModelsRequest` (Bearer hoặc `x-api-key` theo `conn.AuthHeader`).
  Response parse `{data: [{embedding: []float64, index: int}]}`.
- `embedding.Repository.SaveChunks(fileID int64, chunks []analysis.Chunk) ([]int64, error)`
  — insert chunks, trả về id vừa tạo theo đúng thứ tự.
- `embedding.Repository.GenerateAndSave(conn types.ModelConnection, modelID string,
  chunkIDs []int64, texts []string) error` — gọi Client theo batch (1 request, nhiều input),
  map embedding trả về theo `index` vào đúng `chunkIDs[index]`, upsert vào bảng `embeddings`.
- Client nhận `*http.Client` injectable (như `connections.go`) để unit test mock HTTP
  bằng `httptest.Server` — không gọi mạng thật trong test.
- Không thêm IPC ở hạng mục này (chưa có UI dùng A-03 trực tiếp — F-05/A-01 sẽ gọi
  `SaveChunks`+`GenerateAndSave` nội bộ ở hạng mục tích hợp sau, nếu có).

Rủi ro/BR liên quan: BR 3.4 (RAG: chunk → embedding → retrieval). Lỗi API embedding
(timeout/HTTP lỗi) trả error rõ ràng, không panic; không rò `api_key` ra log (giống S-08).
