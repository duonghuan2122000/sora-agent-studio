# Wiki note — D-04 Cache kết quả convert

**Đã làm**: Thêm bảng `file_conversions` (file_id PK, md_content, converted_at) và
IPC `GetOrConvert(fileId)` — trả markdown cache nếu đã convert, convert mới + ghi
cache nếu chưa.

**File code chính**:
- `app/core/database/migrations/0006_file_conversions.sql` (version kế tiếp sau 0005).
- `app/core/internal/files/repository.go`: thêm `GetByID`, `GetOrConvert(fileID, convert func() (string, error))`,
  `getConversion`/`saveConversion` (cache logic tách khỏi parser/converter để dễ test).
- `app/core/app.go`: IPC `GetOrConvert(fileID int64) (string, error)` + helper
  `convertFileToMarkdown(path, fileType)` dispatch tới `parser`+`converter` theo
  fileType (excel/docx/pdf) — tái dùng converter đã có từ D-01/D-02/D-03.
- Test: `app/core/internal/files/repository_test.go` — `TestGetOrConvert_CachesResult`
  (đếm số lần gọi converter qua closure counter: 1 lần đầu, không gọi lại lần 2).

**Quyết định/quy tắc mới**:
- Cache key là `file_id` (PRIMARY KEY, FK tới `files(id)`) — mỗi file chỉ có 1 bản
  convert cache (không versioned theo nội dung file).
- Tách hàm `GetOrConvert` nhận tham số `convert func() (string, error)` thay vì tự
  gọi parser/converter bên trong repository — giữ `internal/files` không phụ thuộc
  `internal/parser`/`internal/converter`, dễ test bằng fake converter đếm số lần gọi.
- IPC không bind trực tiếp `files.Repository`, mà qua `App.GetOrConvert` ở `app.go`
  (theo đúng ranh giới IPC contract ở `pkg/`).

**Trang wiki nên cập nhật**: `wiki/pages/kien-truc-ky-thuat.md` (thêm `file_conversions`
vào mô tả schema SQLite/migration, và IPC `GetOrConvert` vào danh sách IPC contract);
`wiki/pages/nghiep-vu-cot-loi.md` nếu có mô tả luồng convert file.
