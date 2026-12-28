# plan.md — A-02

File thêm/sửa:
- `app/core/internal/analysis/chunk.go` (package mới `analysis`)
- `app/core/internal/analysis/chunk_test.go`

Quyết định kỹ thuật:
- `ChunkMarkdown(content string, maxChunkSize int) []Chunk` — tách theo heading
  (dòng bắt đầu `#`..`######`) để mỗi chunk giữ nguyên ngữ cảnh heading cha gần nhất
  (`Heading` field); nếu một đoạn giữa hai heading dài hơn `maxChunkSize` ký tự, tách
  tiếp theo ranh giới đoạn (dòng trống) để không vượt giới hạn.
- `Chunk{Heading string, Content string, Index int}` — struct đơn giản, không phụ
  thuộc `internal/files`/`internal/converter` để dễ test độc lập (A-03 sẽ dùng kết quả
  này để sinh embedding).
- Không thêm IPC/migration ở hạng mục này — A-02 chỉ là hàm thuần Go, chưa có bảng
  `chunks` (đó là A-03).

Rủi ro/BR liên quan: BR 3.4 (file lớn cần RAG: chunk → embedding → retrieval) — A-02
chỉ làm bước chunk, không chunk theo token (ước lượng theo số ký tự là đủ ở bước này,
A-03/A-01 đã có ước lượng token riêng nếu cần sau).
