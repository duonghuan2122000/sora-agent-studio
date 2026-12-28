# spec.md

**Mã PBI**: A-02
**Hạng mục lộ trình**: A-02

## Mô tả
Chunk nội dung `.md` theo heading/đoạn, giới hạn kích thước mỗi chunk.

- Phạm vi: BE. Ước lượng: 2 giờ. Phụ thuộc: D-04 (✅).
- Tiêu chí xong: `internal/analysis/chunk.go`; unit test với `.md` mẫu nhiều heading.

Theo `docs/nghiep-vu.md` mục 3.4: file lớn (vượt context window) cần RAG — bước đầu
tiên là chunk nội dung `.md` đã convert. Hàm chunk chỉ tạo danh sách đoạn văn bản kèm
heading context, chưa sinh embedding (đó là A-03) và chưa gọi LLM.

Không có điểm cần làm rõ — dùng chế độ gọn (plan + tasks viết chung một lượt).
