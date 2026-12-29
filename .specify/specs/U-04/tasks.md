# Danh sách task: U-04

- [x] T001 Tạo `app/core/internal/update/update.go`: `Config(repo, currentVersion string) (updater.Config, error)` dùng provider `github.New`
- [x] T002 Tạo `app/core/internal/update/update_test.go`: `fakeHost` no-op + mock `updater.Provider`, test 3 case (mới hơn/cũ-bằng/lỗi mạng)
- [x] T003 Sửa `app/core/main.go`: gọi `app.Updater.Init(...)` sau khi tạo `app`, log warning nếu lỗi, không fail cứng
- [x] T004 Chạy `go build ./...` trong `app/core`
- [x] T005 Chạy `go test -tags gtk3 ./...` trong `app/core`, xác nhận package `internal/update` pass
- [x] T006 Build + chạy thử binary thật (`xvfb-run`) xác nhận không crash khi khởi động (updater.Init không lỗi với repo thật)
- [x] T007 Ghi bằng chứng vào `.specify/specs/U-04/evidence/summary.md`
