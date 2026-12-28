# Kế hoạch triển khai: F-05 IPC UploadFile

## File thêm/sửa

- `app/core/database/migrations/0005_files.sql` (mới) — bảng `files`.
- `app/core/internal/files/repository.go` (mới) — `Repository` lưu metadata file + `SelectParser(ext string)` chọn loại parser theo đuôi.
- `app/core/internal/files/repository_test.go` (mới) — unit test chọn parser theo đuôi + test migration/insert bảng `files`.
- `app/core/pkg/events/events.go` — thêm hằng số `FileParsingStarted = "file:parsing-started"`, `FileParsingDone = "file:parsing-done"`.
- `app/ui/src/shared/events.ts` — thêm `FILE_PARSING_STARTED`, `FILE_PARSING_DONE` tương ứng (đồng bộ hợp đồng, dù FE chưa dùng tới khi F-06 làm).
- `app/core/pkg/types/types.go` + `app/ui/src/shared/types.ts` — thêm struct/interface `FileRecord` (id, path, name, fileType, createdAt).
- `app/core/app.go` — thêm field `files *files.Repository` khởi tạo ở `startup`, và method `UploadFile(path string) (types.FileRecord, error)`.

## Quyết định kỹ thuật

- Bảng `files`: `id INTEGER PK AUTOINCREMENT`, `path TEXT`, `name TEXT`, `file_type TEXT` (enum chuỗi: `excel`/`docx`/`pdf`), `created_at TEXT DEFAULT datetime('now')`. Version migration `0005` (tiếp theo sau `0004_history.sql`, kiểm tra `ls migrations/` trước khi ghi để không trùng).
- Chọn parser theo đuôi file (không phân biệt hoa/thường): `.xlsx`/`.csv` → gọi `parser.ParseExcel`; `.docx` → `parser.ParseDocx`; `.pdf` → `parser.ParsePDF`. Đuôi không thuộc danh sách → trả lỗi `fmt.Errorf` rõ ràng, không insert vào bảng `files`, không emit event done thành công.
- Luồng `App.UploadFile`: (1) xác định `file_type` từ đuôi, nếu không hỗ trợ → trả lỗi ngay, không emit event; (2) insert bản ghi vào `files`; (3) `runtime.EventsEmit(ctx, events.FileParsingStarted, record)`; (4) gọi parser tương ứng; (5) nếu lỗi đọc nội dung → emit `FileParsingDone` kèm payload lỗi (field `Error`) rồi trả lỗi; nếu thành công → emit `FileParsingDone` kèm payload thành công rồi trả `FileRecord`.
- Không parse/convert nội dung ra Markdown ở đây (thuộc D-04) — chỉ gọi parser để xác nhận đọc được, không cần giữ lại toàn bộ nội dung đã parse trong hạng mục này (giữ tối giản, F-06/D-04 sẽ tiêu thụ sâu hơn).
- Risk/BR liên quan: `docs/nghiep-vu.md` mục 3.2 (parser riêng từng định dạng, rủi ro PDF scan — không thuộc phạm vi F-05, chỉ PDF có text layer qua `ParsePDF` có sẵn).

## Test

- Unit test Go: chọn đúng loại file theo đuôi (bảng test case các đuôi hợp lệ + 1 đuôi không hỗ trợ), dùng SQLite in-memory hoặc file tạm để test insert/migrate bảng `files`.
- Không cần test FE (ngoài phạm vi BE).
