# Tasks F-07

- [x] T001 Thêm `nowFunc`, `storagePath`, `copyFile` và sửa `Create`/`Delete` trong `app/core/internal/files/repository.go`
- [x] T002 Thêm `appStorageDir()` và cập nhật `UploadFile` trong `app/core/app.go` để truyền `storageDir` và dùng `rec.Path` khi parse
- [x] T003 [P] Sửa các test `Create` cũ và thêm `TestCreate_SourceFileDeleted`, `TestCreate_SeparateMonthFolders`, `TestDelete` trong `app/core/internal/files/repository_test.go`
- [x] T004 Chạy `go test ./internal/files/... -v`, ghi log bằng chứng vào `.specify/specs/F-07/evidence/go-test-files.log`
