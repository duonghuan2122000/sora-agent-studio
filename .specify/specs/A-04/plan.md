# Plan (chế độ gọn)

File thêm/sửa:
- `app/core/internal/embedding/retrieval.go` (mới): `ScoredChunk`, `TopKChunks`, cosine similarity helper.
- `app/core/internal/embedding/retrieval_test.go` (mới): unit test với embedding giả cố định.

Quyết định kỹ thuật:
- Đặt trong cùng gói `embedding` (dùng chung `Repository.db`), method `(r *Repository) TopKChunks(...)`.
- Đọc vector bằng `json.Unmarshal` lại TEXT đã lưu ở A-03 (giữ nguyên định dạng, không đổi schema).
- Cosine similarity thuần Go (`dot/(normA*normB)`), vector độ dài khác nhau hoặc norm = 0 → coi similarity = -1 (loại khỏi top-k) thay vì lỗi, để tolerant dữ liệu hỏng.
- Sắp xếp bằng `sort.Slice` giảm dần theo Score; cắt tối đa k phần tử.

Rủi ro/BR liên quan:
- Không có BR nghiệp vụ riêng cho A-04 trong docs/nghiep-vu.md (bước kỹ thuật nội bộ RAG), không sửa docs/nghiep-vu.md.
- Rủi ro: vector rỗng/độ dài không khớp (dữ liệu hỏng) — xử lý tolerant, có test riêng.
