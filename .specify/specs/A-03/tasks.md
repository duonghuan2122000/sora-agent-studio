# tasks.md — A-03

- [ ] T001 Viết `app/core/database/migrations/0007_chunks_embeddings.sql` (bảng `chunks`, `embeddings`, FK + UNIQUE chunk_id)
- [ ] T002 Viết `app/core/internal/embedding/embedding.go`: struct `Chunk`/request-response types, `Client.FetchEmbeddings`, `Repository.SaveChunks`, `Repository.GenerateAndSave`
- [ ] T003 [P] Viết `app/core/internal/embedding/embedding_test.go`: test `SaveChunks` lưu đúng liên kết `file_id`; test `GenerateAndSave` với `httptest.Server` giả lập API embedding (thành công + lỗi HTTP); test map embedding theo đúng chunk
- [ ] T004 Chạy `go build ./... && go test ./...` trong `app/core`, lưu log tóm tắt vào `.specify/specs/A-03/evidence/go-test.log`
