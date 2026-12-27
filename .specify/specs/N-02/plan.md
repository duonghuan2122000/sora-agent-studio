# Plan: N-02 — SQLite + migration runner

File thêm/sửa:
- `app/core/database/migrations/0001_init.sql` — migration đầu tiên, tạo `schema_migrations`.
- `app/core/database/migrations/embed.go` — `embed.FS` nhúng các file `.sql` cùng thư mục.
- `app/core/internal/database/migrate.go` — `Open(path)` mở SQLite; `Migrate(db)` đọc tên file
  `<version>_<name>.sql`, sắp xếp theo version, chạy từng migration trong 1 transaction, ghi
  `schema_migrations`, bỏ qua migration đã áp dụng.
- `app/core/internal/database/migrate_test.go` — test thứ tự áp dụng, idempotent, và chạy thật
  trên thư mục migration embed.
- `app/core/app.go` — gọi `database.Open` + `database.Migrate` trong `startup()`.

Quyết định kỹ thuật:
- Driver `modernc.org/sqlite` (pure Go, không CGO) — build Linux cloud không cần gcc/libsqlite3-dev.
- Migration runner tự viết (không dùng `golang-migrate`...) theo yêu cầu CLAUDE.md.
- DB path: `os.UserConfigDir()/sora-agent-studio/app.db`.

Rủi ro: chưa có N-06 (lint/test tooling chung) nên chưa chạy `golangci-lint`; đã chạy
`go vet` + `go test` thủ công.
