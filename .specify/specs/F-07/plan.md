# Plan F-07 (chế độ gọn)

File thêm/sửa:
- `app/core/internal/files/repository.go` — `Create` nhận thêm `storageDir`,
  copy file nguồn vào `storageDir/files/YYYY/MM/<id>.<ext>` rồi update cột
  `path`; thêm `Delete(id)` dọn bản sao vật lý; thêm `nowFunc` (var, override
  được trong test) và helper `storagePath`/`copyFile`.
- `app/core/app.go` — `UploadFile` lấy `appStorageDir()` (mới, cạnh
  `appDBPath`/`appMasterKeyPath`) truyền vào `files.Create`; parser dùng
  `rec.Path` (bản sao) thay vì `path` gốc.
- `app/core/internal/files/repository_test.go` — sửa các lời gọi `Create` cũ
  theo chữ ký mới; thêm `TestCreate_SourceFileDeleted`,
  `TestCreate_SeparateMonthFolders`, `TestDelete`.

Quyết định kỹ thuật chính:
- Giữ `files` table không đổi schema (không cần migration mới) — chỉ đổi giá
  trị cột `path` từ đường dẫn gốc sang đường dẫn bản sao.
- Thứ tự: insert row (lấy `id`) → copy file dùng `id` làm tên → `UPDATE`
  `path` — tránh cần biết `id` trước khi insert.
- `nowFunc` biến package-level để test giả lập 2 tháng khác nhau mà không cần
  đổi chữ ký hàm public.
- Không thêm IPC `DeleteFile` mới (ngoài phạm vi F-07); `Delete` chỉ ở tầng
  repository, có unit test riêng, sẵn sàng cho hạng mục xoá file sau này dùng
  lại.

BR/rủi ro liên quan: tránh mất nội dung khi user xoá/di chuyển file gốc sau
upload (lý do chính của hạng mục); không dọn thư mục rỗng sau khi xoá file
cuối trong tháng (chấp nhận, ngoài phạm vi).
