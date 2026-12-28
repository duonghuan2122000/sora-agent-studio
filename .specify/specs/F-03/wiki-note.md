# Wiki note: F-03 Parser PDF (text layer)

- Đã làm: `internal/parser/pdf.go` — `ParsePDF(path) ([]Page, error)`, `Page{Number, Text}`, trích text theo trang từ PDF có text layer.
- File code chính: `app/core/internal/parser/pdf.go`, test `app/core/internal/parser/pdf_test.go`.
- Dependency mới: `github.com/ledongthuc/pdf` (pure Go, không cgo) thêm vào `app/core/go.mod`.
- Quyết định/quy tắc mới:
  - Parser PDF chỉ xử lý text layer; PDF scan/ảnh trả trang với `Text: ""`, không coi là lỗi (ghi trong doc comment `ParsePDF`).
  - Lỗi mở file/parse trả qua `error` chuẩn Go, không panic.
  - Chưa export qua IPC — nằm trong `internal/parser`, sẽ được `UploadFile` (F-05) gọi tới sau.
- Trang wiki nên cập nhật: `wiki/pages/nghiep-vu-cot-loi.md` (mục đọc file PDF — nay đã có parser text layer cho PDF, còn PDF scan/OCR vẫn là rủi ro mở, xem F-04); `wiki/pages/lo-trinh-va-lan.md` (F-03 chuyển trạng thái, F-05/D-03 giờ có thể bắt đầu dùng parser này).
