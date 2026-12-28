# spec.md

**Mã PBI**: A-03
**Hạng mục lộ trình**: A-03

## Mô tả
Sinh embedding cho từng chunk (gọi API embedding qua kết nối đã cấu hình ở làn S) +
migration bảng `chunks`/`embeddings`.

- Phạm vi: BE. Ước lượng: 3 giờ. Phụ thuộc: A-02 (✅), S-02 (✅).
- Tiêu chí xong: Unit test với embedding client giả lập (mock HTTP); lưu đúng liên kết
  chunk ↔ file.

Theo `docs/nghiep-vu.md` mục 3.4: file lớn (vượt context window) cần RAG — chunk (A-02)
→ **embedding (A-03)** → retrieval (A-04). Hạng mục này: (1) migration lưu chunk đã tách
(từ `analysis.ChunkMarkdown`, A-02) gắn với `file_id`, và vector embedding tương ứng;
(2) client gọi API embedding qua kết nối model đã cấu hình (bảng `model_connections`,
S-02/S-08) theo chuẩn OpenAI-compatible `POST {base_url}/embeddings`.

Không có điểm cần làm rõ — dùng chế độ gọn (plan + tasks viết chung một lượt).
