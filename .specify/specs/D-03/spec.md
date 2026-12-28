# Spec D-03

**Mã PBI**: D-03
**Hạng mục lộ trình**: D-03

Hạng mục lộ trình D-03: Converter PDF → Markdown: text theo trang → đoạn văn Markdown (không đoán heading phức tạp ở bước này)

- Phạm vi: BE
- Giờ ước lượng: 2
- Phụ thuộc: F-03 (✅ đã xong)
- Tiêu chí xong: `internal/converter/pdf.go`; unit test cơ bản (giữ ngắt đoạn, không mất nội dung)

Ghi chú: chỉ làm đúng hạng mục này; đầu vào là `[]parser.Page` từ `ParsePDF` (F-03); đầu ra là một chuỗi Markdown nối các đoạn văn bằng dòng trống, không suy luận heading.
