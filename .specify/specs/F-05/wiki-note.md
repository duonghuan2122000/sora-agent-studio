# Wiki note: F-05 IPC UploadFile

- Đã làm: thêm IPC `App.UploadFile(path)` — nhận đường dẫn file, lưu metadata vào bảng `files` mới (migration `0005_files.sql`), chọn parser theo đuôi file (Excel/Word/PDF, không phân biệt hoa/thường), emit event `file:parsing-started`/`file:parsing-done` qua `runtime.EventsEmit`.
- File code chính:
  - `app/core/database/migrations/0005_files.sql` (bảng `files`: id, path, name, file_type, created_at)
  - `app/core/internal/files/repository.go` (`SelectParserType`, `Create`) + `repository_test.go`
  - `app/core/pkg/events/events.go` + `app/ui/src/shared/events.ts` — thêm `FileParsingStarted`/`FileParsingDone`
  - `app/core/pkg/types/types.go` + `app/ui/src/shared/types.ts` — thêm `FileRecord`
  - `app/core/app.go` — field `files`, khởi tạo ở `startup()`, method `UploadFile`
- Quyết định/quy tắc mới:
  - Đuôi file không hỗ trợ → trả lỗi sớm, không insert `files`, không emit event (tránh ghi nhận "file trong phiên" cho file lỗi).
  - Chưa giữ lại nội dung đã parse (chỉ gọi parser để xác nhận đọc được) — D-04 sẽ convert + cache riêng.
  - Migration tiếp theo sau `0004_history.sql` là `0005` — kiểm tra `ls migrations/` trước khi thêm để tránh trùng version (từng xảy ra ở M-07/S-06).
- Trang wiki nên cập nhật: `wiki/pages/kien-truc-ky-thuat.md` (thêm `app/core/internal/files/` vào cấu trúc, ví dụ bảng `files`/migration `0005`), `wiki/pages/nghiep-vu-cot-loi.md` (luồng nạp file giờ đã có IPC thật, chưa có FE — chờ F-06), `wiki/pages/lo-trinh-va-lan.md` (F-05 đã xong, mở đường cho F-06/D-04).
- Lưu ý môi trường: `go build ./app/core/...` báo lỗi `embed frontend/dist` — lỗi có sẵn từ trước (xác nhận bằng `git stash`), không do F-05; đã build/test qua bằng cách tạm tạo `frontend/dist` rỗng khi kiểm tra, không commit thư mục đó.
