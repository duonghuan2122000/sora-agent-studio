# Kế hoạch triển khai: F-01 Parser Excel

## File thêm/sửa

- `app/core/internal/parser/excel.go` (mới): hàm `ParseExcel(path string) ([]Sheet, error)` — đọc `.xlsx` qua `excelize`, đọc `.csv` qua `encoding/csv` chuẩn, trả về `[]Sheet{Name string, Rows [][]string}`.
- `app/core/internal/parser/excel_test.go` (mới): unit test dùng file mẫu nhỏ tạo ngay trong test (không cần file đính kèm binary) — nhiều sheet, ô trống, số/ngày, csv, file lỗi.
- `app/core/go.mod`/`go.sum`: thêm dependency `github.com/xuri/excelize/v2` (thư viện đọc `.xlsx` phổ biến, thuần Go, không cần cgo ngoài sqlite đã có).

## Quyết định kỹ thuật chính

- `Sheet` struct định nghĩa cục bộ trong `internal/parser` (chưa qua IPC nên không đưa vào `pkg/types/types.go` ở hạng mục này — F-05 sẽ quyết định có cần expose ra IPC/UI hay không).
- `.csv`: coi là 1 sheet, tên sheet = tên file bỏ đuôi mở rộng (`filepath.Base` trừ ext), dùng `encoding/csv` để giữ đúng số cột từng dòng (`FieldsPerRecord = -1` để cho phép số cột không đều).
- Giá trị ô: lấy chuỗi hiển thị (`excelize` `GetRows` trả về giá trị đã tính sẵn dạng string) — không tự parse số/ngày thành kiểu riêng, khớp giả định trong spec.
- Ô trống: `excelize.GetRows` có thể trả hàng ngắn hơn số cột thực; cần pad về đúng độ dài cột dài nhất của sheet đó để không bị lệch cột khi ô cuối hàng trống — ghi rõ trong code comment.
- Lỗi đọc file (không mở được, sai định dạng) trả về qua `error` chuẩn Go, không panic.

## Rủi ro / BR liên quan

- BR mục 3.2 `docs/nghiep-vu.md`: "Excel (.xlsx/.csv): trích xuất theo sheet, giữ cấu trúc hàng/cột" — đây là yêu cầu gốc, đã bám sát trong spec.
- Rủi ro: thêm dependency ngoài (`excelize`) cần mạng khi `go mod tidy`/`go build` — nếu môi trường build chặn, cân nhắc viết parser `.xlsx` thủ công (xlsx là file zip + XML) nhưng sẽ tốn nhiều giờ hơn ước lượng 3h; ưu tiên dùng excelize trước.
- Không đụng tới IPC/events — đúng phạm vi làn F (file riêng `internal/parser/`), không xung đột với làn khác.
