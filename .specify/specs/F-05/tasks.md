# Tasks: F-05 IPC UploadFile

- [X] T001 Thêm migration `app/core/database/migrations/0005_files.sql` tạo bảng `files` (id, path, name, file_type, created_at)
- [X] T002 [P] Thêm hằng số event `FileParsingStarted`, `FileParsingDone` vào `app/core/pkg/events/events.go`
- [X] T003 [P] Thêm hằng số tương ứng `FILE_PARSING_STARTED`, `FILE_PARSING_DONE` vào `app/ui/src/shared/events.ts`
- [X] T004 [P] Thêm struct `FileRecord` vào `app/core/pkg/types/types.go`
- [X] T005 [P] Thêm interface `FileRecord` tương ứng vào `app/ui/src/shared/types.ts`
- [X] T006 Tạo `app/core/internal/files/repository.go`: `Repository` (New(db)), `SelectParserType(ext string) (string, error)` chọn `excel`/`docx`/`pdf` theo đuôi (không phân biệt hoa/thường, lỗi nếu không hỗ trợ), `Create(path, name, fileType string) (types.FileRecord, error)` insert bảng `files`
- [X] T007 Viết unit test `app/core/internal/files/repository_test.go`: test `SelectParserType` cho `.xlsx`/`.csv`/`.docx`/`.pdf`/hoa-thường lẫn lộn/đuôi không hỗ trợ; test `Create` ghi đúng vào bảng `files` trên DB tạm đã migrate
- [X] T008 Thêm field `files *files.Repository` vào struct `App`, khởi tạo trong `startup()` tại `app/core/app.go`
- [X] T009 Thêm method `App.UploadFile(path string) (types.FileRecord, error)` tại `app/core/app.go`: chọn parser theo đuôi (lỗi sớm nếu không hỗ trợ), insert `files`, `runtime.EventsEmit` `FileParsingStarted`, gọi parser tương ứng, `runtime.EventsEmit` `FileParsingDone` (kèm lỗi nếu có), trả kết quả
- [X] T010 Chạy `go test ./app/core/... 2>&1 | tail -40`, sửa lỗi nếu có, ghi log tóm tắt vào `.specify/specs/F-05/evidence/go-test.log`
- [X] T011 Chạy `golangci-lint run ./app/core/... 2>&1 | tail -40` (nếu có cài), ghi log vào `.specify/specs/F-05/evidence/lint.log`; nếu không có `golangci-lint` trong môi trường, ghi chú rõ trong log thay vì bỏ qua âm thầm
