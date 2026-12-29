# Kế hoạch triển khai: K-01 — Nhận diện URL trong câu hỏi

## File sẽ thêm/sửa

- `app/core/internal/webcrawl/detect.go` (mới) — `var urlRe = regexp.MustCompile(...)`; `func ExtractURL(text string) (string, bool)` trả URL đầu tiên tìm được (đã trim dấu câu/ngoặc bao quanh) và `true`, hoặc `("", false)` nếu không có.
- `app/core/internal/webcrawl/detect_test.go` (mới) — test FR-001..FR-004.
- `.specify/specs/K-01/evidence/summary.md`.

## Quyết định kỹ thuật chính

1. Dùng `regexp` chuẩn thư viện Go, không thêm dependency mới (hạng mục N (hợp đồng), ưu tiên tối giản).
2. Regex bắt `https?://[^\s<>"']+` rồi trim thêm các dấu câu cuối (`.`, `,`, `)`, `]`, `"`, `'`) khỏi kết quả — tránh dấu câu kết thúc câu dính vào URL.
3. Không thêm field/event mới trong `types.go`/`events.go` — package thuần nội bộ Go, dùng ở K-05.

## Rủi ro / điểm cần chú ý

- Regex đơn giản có thể chưa xử lý mọi edge case URL kỳ dị (query string chứa ký tự đặc biệt...) — chấp nhận được vì phạm vi K-01 chỉ cần đúng với URL thông thường người dùng dán vào chat; các case phức tạp hơn để ngoài phạm vi (ghi trong spec).
