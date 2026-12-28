# Đặc tả: SQLite + migration runner

**Mã PBI**: N-02
**Hạng mục lộ trình**: N-02

## Mô tả

App cần một cơ chế lưu trữ cục bộ bền vững (SQLite) và một cách áp dụng
thay đổi schema theo thời gian (migration) mà không cần ORM ngoài.

## Yêu cầu chức năng

- FR1: App mở (hoặc tạo mới) một file SQLite cục bộ khi khởi động.
- FR2: Hệ thống đọc các file `.sql` versioned trong
  `app/core/database/migrations/`, áp dụng tuần tự theo số thứ tự tăng dần.
- FR3: Mỗi migration đã áp dụng được ghi vào bảng `schema_migrations` để
  không áp dụng lại ở lần chạy sau (idempotent).
- FR4: Migration đầu tiên (`0001_init.sql`) chỉ tạo bảng `schema_migrations`
  rỗng.

## Tiêu chí thành công

- App khởi động không lỗi với DB rỗng lẫn DB đã có một phần migration.
- Chạy lại migration nhiều lần không gây lỗi hay áp dụng trùng.

## Giả định

- Dùng driver SQLite thuần Go (`modernc.org/sqlite`) để tránh phụ thuộc CGO,
  phù hợp môi trường build Linux cloud không GUI thật.
- Vị trí file DB: thư mục config người dùng hệ điều hành
  (`os.UserConfigDir()/sora-agent-studio/app.db`).

## Ngoài phạm vi

- Migration rollback (down migration) — chưa có yêu cầu nghiệp vụ.
- Mã hoá DB — để quyết định sau cùng S-02 (bảo mật kết nối model).
