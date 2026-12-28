# Wiki note — A-04

- Đã làm: truy xuất top-k chunk liên quan theo câu hỏi bằng cosine similarity trên embedding
  đã lưu (A-03). Hàm `(*Repository).TopKChunks(fileID, queryVector, k)` đọc chunk+embedding
  của 1 file, tính cosine similarity, trả về top-k giảm dần theo Score.
- File code chính:
  - `app/core/internal/embedding/retrieval.go` (mới) — `ScoredChunk`, `TopKChunks`, `cosineSimilarity`.
  - `app/core/internal/embedding/retrieval_test.go` (mới) — 4 unit test (thứ tự top-k, bỏ qua
    chunk thiếu embedding, k > số chunk, k <= 0).
- Quyết định/quy tắc mới:
  - Đặt trong cùng gói `embedding` (dùng chung `Repository.db`), không tạo gói riêng cho RAG.
  - Vector hỏng/độ dài khác nhau/norm = 0 → bị loại khỏi kết quả (tolerant), không làm lỗi
    toàn bộ truy vấn.
  - Không sinh embedding câu hỏi ở đây — nhận `queryVector` đã tính sẵn (dùng `FetchEmbeddings`
    có sẵn từ A-03), giữ A-04 thuần truy xuất.
- Trang wiki nên cập nhật: `wiki/pages/nghiep-vu-cot-loi.md` (mục Hỏi đáp — bổ sung bước
  truy xuất top-k chunk) và `wiki/pages/kien-truc-ky-thuat.md` (gói `internal/embedding` nay có
  thêm truy xuất, không chỉ sinh embedding).
- Chưa làm (ngoài phạm vi A-04): A-05 ghép luồng hỏi đáp gọi LLM dùng kết quả `TopKChunks` này.
