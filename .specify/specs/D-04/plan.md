# plan.md — D-04

File thêm/sửa:
- `app/core/database/migrations/0006_file_conversions.sql` (version kế tiếp sau 0005)
- `app/core/internal/files/repository.go`: `GetByID`, `GetOrConvert`, cache helpers
- `app/core/internal/files/repository_test.go`: test cache
- `app/core/app.go`: IPC `GetOrConvert(fileId)` + `convertFileToMarkdown`

Quyết định kỹ thuật: `GetOrConvert` nhận `convert func() (string, error)` để tách cache
khỏi parser/converter thật, dễ test đếm số lần gọi. Dispatch convert thật đặt ở
`app.go` (tái dùng `internal/parser` + `internal/converter` có sẵn từ D-01/D-02/D-03),
không đưa phụ thuộc parser/converter vào package `files`.

Rủi ro/BR liên quan: migration version phải không trùng với migration khác đang làm
song song (M-06, S-08) — đã `ls migrations/` trước khi đặt số 0006.
