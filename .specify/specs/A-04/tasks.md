# Tasks

- [x] T001 Viết `ScoredChunk` struct + `TopKChunks` method + cosine similarity helper trong `app/core/internal/embedding/retrieval.go`
- [x] T002 [P] Viết unit test `app/core/internal/embedding/retrieval_test.go`: top-k đúng thứ tự với embedding giả cố định, chunk thiếu embedding bị bỏ qua, k > số chunk, k <= 0
- [x] T003 Chạy `go test ./app/core/...` và `golangci-lint run ./app/core/...`, lưu log tóm tắt vào `.specify/specs/A-04/evidence/go-test.log`
- [x] T004 Ghi `.specify/specs/A-04/wiki-note.md` (≤25 dòng) theo yêu cầu chế độ `--batch`
