# tasks.md — A-02

- [x] T001 Tạo `app/core/internal/analysis/chunk.go` với `Chunk` struct và `ChunkMarkdown(content string, maxChunkSize int) []Chunk`
- [x] T002 [P] Thêm test `TestChunkMarkdown_SplitsByHeading` + `TestChunkMarkdown_RespectsMaxSize` trong `app/core/internal/analysis/chunk_test.go` với `.md` mẫu nhiều heading
- [x] T003 Chạy `go test ./internal/analysis/...` và lưu log bằng chứng vào `.specify/specs/A-02/evidence/test-chunk.log`
