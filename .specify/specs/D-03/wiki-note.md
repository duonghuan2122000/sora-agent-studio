# Wiki note D-03

- Đã làm: Converter PDF → Markdown, nhận `[]parser.Page` (từ F-03), nối các đoạn văn giữ ngắt đoạn, gộp khoảng trắng/xuống dòng ngẫu nhiên trong đoạn, bỏ qua trang rỗng. Không đoán heading (để lại cho hạng mục sau nếu cần).
- File code chính: `app/core/internal/converter/pdf.go` (hàm `PDFToMarkdown`), test ở `app/core/internal/converter/pdf_test.go`.
- Quyết định/quy tắc mới: package `internal/converter` là nơi chứa mọi converter (PDF/Word/Excel → Markdown), song song với `internal/parser`; tách đoạn bằng regex 2+ dòng trống; chưa có IPC export (chờ D-04/F-05 nối `GetOrConvert`).
- Trang wiki nên cập nhật: `wiki/pages/kien-truc-ky-thuat.md` (thêm `internal/converter` vào cấu trúc `app/core`), `wiki/pages/lo-trinh-va-lan.md` (D-03 ✅).
