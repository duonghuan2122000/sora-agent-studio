# Tasks: N-02

- [x] T001 Tạo `app/core/database/migrations/0001_init.sql` (bảng `schema_migrations` rỗng)
- [x] T002 Tạo `app/core/database/migrations/embed.go` (embed.FS các file .sql)
- [x] T003 Viết migration runner `app/core/internal/database/migrate.go` (`Open`, `Migrate`)
- [x] T004 [P] Unit test `app/core/internal/database/migrate_test.go` (thứ tự, idempotent, thư mục thật)
- [x] T005 Gọi `database.Open` + `database.Migrate` trong `app/core/app.go` `startup()`
- [x] T006 Chạy `go vet`/`go test` và lưu log bằng chứng vào `.specify/specs/N-02/evidence/go-test.log`
