# Kế hoạch triển khai: F-03 Parser PDF (text layer)

## File thêm/sửa

- `app/core/go.mod`, `app/core/go.sum` — thêm dependency `github.com/ledongthuc/pdf` (thư viện Go thuần, đọc text layer PDF, không cần binding C/OCR).
- `app/core/internal/parser/pdf.go` — mới: hàm `ParsePDF(path string) ([]Page, error)`, struct `Page{Number int, Text string}` nội bộ (chưa qua IPC nên không đụng `pkg/types`).
- `app/core/internal/parser/pdf_test.go` — mới: unit test với PDF mẫu nhiều trang (sinh file test bằng code, không commit binary PDF lớn).

## Quyết định kỹ thuật chính

- Dùng `github.com/ledongthuc/pdf` vì pure Go, không cần cgo/binary ngoài — phù hợp môi trường cloud Linux không GUI.
- `Page.Number` đánh số từ 1, giữ đúng thứ tự trang.
- Lỗi mở file/parse trả qua `error` chuẩn Go (`fmt.Errorf` wrap), không panic — caller (IPC layer ở F-05 sau này) tự xử lý.
- Trang không có text layer (hoặc PDF scan) trả `Text: ""` thay vì lỗi — đúng theo FR-004/giả định trong spec.
- Không export qua `pkg/` ở hạng mục này (đây chỉ là parser nội bộ `internal/parser`, IPC `UploadFile` nối dây ở F-05).

## Rủi ro / BR liên quan

- BR docs/nghiep-vu.md 3.2: "file PDF scan không có text layer cần OCR riêng" — xử lý bằng cách ghi rõ giới hạn trong doc comment của `ParsePDF`, không coi là lỗi.
- Thư viện PDF bên thứ 3 có thể không xử lý mọi biến thể PDF (mã hoá, PDF/A phức tạp) — ghi giới hạn tương tự, không trong phạm vi 3 giờ để xử lý mọi edge case.
- Test cần PDF mẫu nhiều trang: sinh trực tiếp trong test bằng một PDF tối giản viết tay (text layer đơn giản) để tránh phụ thuộc file binary ngoài repo.
