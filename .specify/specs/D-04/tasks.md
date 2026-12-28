# tasks.md — D-04

- [x] T001 Thêm migration `app/core/database/migrations/0006_file_conversions.sql`
- [x] T002 Thêm `GetByID`, `GetOrConvert`, `getConversion`, `saveConversion` trong `app/core/internal/files/repository.go`
- [x] T003 [P] Thêm test `TestGetOrConvert_CachesResult` trong `app/core/internal/files/repository_test.go`
- [x] T004 Thêm IPC `App.GetOrConvert` + helper `convertFileToMarkdown` trong `app/core/app.go`
- [x] T005 Chạy `go test ./internal/files/...` và lưu log bằng chứng vào `.specify/specs/D-04/evidence/test-GetOrConvert.log`
