# Wiki note: F-01 Parser Excel

- Đã làm: parser đọc file `.xlsx`/`.csv` theo sheet, giữ cấu trúc hàng/cột, trả về `[]Sheet{Name, Rows [][]string}`.
- File code chính:
  - `app/core/internal/parser/excel.go` — hàm `ParseExcel(path string) ([]Sheet, error)`.
  - `app/core/internal/parser/excel_test.go` — unit test (nhiều sheet, ô trống, số/ngày, csv, file lỗi).
- Dependency mới: `github.com/xuri/excelize/v2` (thêm vào `app/core/go.mod`).
- Quyết định/quy tắc mới:
  - `Sheet` struct định nghĩa cục bộ trong `internal/parser`, chưa đưa vào `pkg/types/types.go` (chưa qua IPC ở hạng mục này).
  - Giá trị ô giữ dạng chuỗi hiển thị (không parse riêng số/ngày).
  - `.csv` coi là 1 sheet, tên = tên file bỏ đuôi mở rộng.
  - Ô trống cuối hàng được pad lại đúng độ dài cột dài nhất của sheet (excelize cắt bớt ô trống cuối hàng mặc định).
- Trang wiki nên cập nhật: `wiki/pages/nghiep-vu-cot-loi.md` (mục đọc file Excel, nhóm năng lực 2) và `wiki/pages/kien-truc-ky-thuat.md` (ghi nhận dependency `excelize` cho làn F).
- Chưa làm (ngoài phạm vi F-01): expose qua IPC (F-05), chuyển đổi sang `.md` (D-01), xử lý file Excel có mật khẩu/quá lớn.
