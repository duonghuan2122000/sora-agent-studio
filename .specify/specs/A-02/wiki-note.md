# wiki-note.md — A-02

- Đã làm: hàm `ChunkMarkdown(content string, maxChunkSize int) []Chunk` tách nội dung
  `.md` theo heading (`#`..`######`), mỗi chunk giữ `Heading` cha gần nhất; nếu nội
  dung dưới một heading vượt `maxChunkSize` ký tự thì tách tiếp theo ranh giới đoạn
  (dòng trống), cắt cứng nếu một đoạn đơn lẻ vẫn vượt giới hạn.
- File code chính: `app/core/internal/analysis/chunk.go` (package mới `analysis`),
  test `app/core/internal/analysis/chunk_test.go`.
- Quyết định/quy tắc mới: package `analysis` không phụ thuộc `internal/files`/
  `internal/converter` — chỉ nhận `string` markdown và trả `[]Chunk`, để A-03 (sinh
  embedding) dùng lại độc lập, dễ test. Chưa có IPC/migration ở bước này (A-02 chỉ
  là hàm thuần Go dùng nội bộ core).
- Giới hạn kích thước dùng số ký tự (`len()` trên string, không phải token) — nếu
  A-03 cần giới hạn theo token thì có thể cần đổi `maxChunkSize` sang ước lượng token
  giống cách A-01 đã làm.
- Trang wiki nên cập nhật: `wiki/pages/kien-truc-ky-thuat.md` (thêm `app/core/internal/analysis/`
  vào cấu trúc thư mục core); `wiki/pages/lo-trinh-va-lan.md` (A-02 đã xong, A-03 đủ
  điều kiện chạy tiếp vì D-04 và A-02 đều ✅).
