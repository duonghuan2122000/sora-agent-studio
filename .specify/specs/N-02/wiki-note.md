# Wiki note — N-02 (SQLite + migration runner)

Đã làm: migration runner tự viết + migration đầu tiên, gắn vào startup app.

File code chính:
- `app/core/database/migrations/0001_init.sql`
- `app/core/database/migrations/embed.go`
- `app/core/internal/database/migrate.go`
- `app/core/internal/database/migrate_test.go`
- `app/core/app.go` (gọi migrate khi startup)

Quyết định/quy tắc mới (nên đưa vào `wiki/pages/kien-truc-ky-thuat.md`):
- Driver SQLite: `modernc.org/sqlite` (pure Go, không CGO) — lý do: build Linux cloud
  không có gcc/libsqlite3-dev sẵn, và tránh phụ thuộc toolchain khi cross-build
  Windows/macOS sau này.
- Quy ước đặt tên file migration: `<version 4 chữ số>_<tên>.sql` trong
  `app/core/database/migrations/`, version tăng dần, không được trùng/nhảy cóc bất quy tắc
  (runner chỉ sort theo số, không validate liên tục — ghi chú rủi ro nếu cần strict hơn).
- Migration chạy từng transaction riêng; đã áp dụng thì ghi `schema_migrations(version, name, applied_at)`.
- Vị trí DB mặc định: `os.UserConfigDir()/sora-agent-studio/app.db`.

Trang wiki nên cập nhật: `wiki/pages/kien-truc-ky-thuat.md` (thêm mục SQLite/migration runner
vào phần kiến trúc Core), `wiki/pages/lo-trinh-va-lan.md` (N-02 chuyển sang hoàn thành, mở khoá
M-07/S-02/S-06).

Giới hạn môi trường: chưa chạy được `golangci-lint`/`make check` vì N-06 (lint tooling) chưa
thi công; đã verify bằng `go vet` + `go test ./...` (xem `evidence/go-test.log`).
