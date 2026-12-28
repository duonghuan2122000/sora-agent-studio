# Plan D-03 (chế độ gọn)

- File mới: `app/core/internal/converter/pdf.go`, `app/core/internal/converter/pdf_test.go`.
- Quyết định kỹ thuật: hàm `PDFToMarkdown(pages []parser.Page) string`; tách đoạn văn bằng regex 2+ dòng trống (`\n\s*\n+`); gộp khoảng trắng/xuống dòng ngẫu nhiên trong một đoạn về một dấu cách; nối các đoạn bằng `\n\n`; bỏ qua trang rỗng/toàn khoảng trắng.
- Không đoán heading (đúng phạm vi D-03); không sửa `types.go`/`events.go` vì chưa có IPC ở bước này.
- Rủi ro: PDF xuống dòng ngắt giữa câu (line-break ngẫu nhiên của text layer) — xử lý bằng cách gộp khoảng trắng trong từng đoạn thay vì giữ nguyên xuống dòng.
