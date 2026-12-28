# Spec

**Mã PBI**: A-04
**Hạng mục lộ trình**: A-04

## Mô tả

Hạng mục lộ trình A-04: Truy xuất top-k chunk liên quan theo câu hỏi (cosine similarity trên embedding đã lưu)

- Phạm vi: BE
- Ước lượng: 2 giờ
- Phụ thuộc: A-03 (✅)
- Tiêu chí xong: Unit test với bộ embedding giả cố định, trả đúng thứ tự top-k kỳ vọng

## Bối cảnh

A-03 đã sinh và lưu embedding cho từng chunk vào bảng `chunks`/`embeddings` (TEXT JSON array float64),
trong `app/core/internal/embedding/embedding.go` (gói `embedding`, struct `Repository`).

A-04 bổ sung bước truy xuất: nhận một embedding câu hỏi (đã sinh sẵn bằng `FetchEmbeddings`) và `fileID`,
đọc toàn bộ embedding của các chunk thuộc file đó, tính cosine similarity, trả về top-k chunk theo thứ tự
giảm dần độ tương đồng. Đây là bước thuần BE, không đụng IPC/UI, không có `[CẦN LÀM RÕ]`.

## Yêu cầu

1. Hàm `TopKChunks(fileID int64, queryVector []float64, k int) ([]ScoredChunk, error)` trong gói `embedding`:
   - Đọc các chunk của `fileID` kèm embedding (JOIN `chunks`/`embeddings`).
   - Bỏ qua chunk chưa có embedding (không lỗi toàn bộ truy vấn).
   - Tính cosine similarity giữa `queryVector` và từng vector chunk.
   - Sắp xếp giảm dần theo similarity, trả về tối đa `k` phần tử đầu.
   - `k <= 0` → trả về rỗng. Không có chunk nào có embedding → trả về rỗng, không lỗi.
2. `ScoredChunk` struct: `ChunkID int64`, `Heading string`, `Content string`, `Score float64`.
3. Unit test dùng bộ embedding giả cố định (chèn thẳng vào SQLite in-memory, không gọi HTTP thật) để
   kiểm tra thứ tự top-k đúng kỳ vọng, kể cả khi `k` nhỏ hơn tổng số chunk và khi có chunk thiếu embedding.

## Ngoài phạm vi

- Không làm A-05 (ghép luồng hỏi đáp gọi LLM), không sinh embedding câu hỏi (dùng `FetchEmbeddings` đã có sẵn).
- Không tối ưu hiệu năng cho số lượng chunk lớn (ANN/index vector) — chấp nhận quét tuyến tính trong phạm vi 1 file.
