# Bằng chứng test: F-05 IPC UploadFile

## T007 — unit test chọn parser theo đuôi file + migration/insert bảng `files`

| # | Case | Input | Expected | Actual | Kết quả |
|---|------|-------|----------|--------|---------|
| 1 | `TestSelectParserType` | `.xlsx`, `.csv`, `.docx`, `.pdf`, `.XLSX`, `.PDF` (hoa/thường), `.txt`, `.png` | Trả đúng loại (`excel`/`docx`/`pdf`) cho đuôi hợp lệ bất kể hoa/thường; trả lỗi cho đuôi không hỗ trợ | Đúng như kỳ vọng cho cả 8 case | PASS |
| 2 | `TestCreate` | `Create("/tmp/bao-cao.xlsx", "bao-cao.xlsx", "excel")` trên DB SQLite in-memory đã chạy migration `0005_files.sql` | Insert thành công, trả về `FileRecord` có `id != 0`, đúng `path`/`name`/`fileType`, có `createdAt`; đếm số dòng trong bảng `files` = 1 | Đúng như kỳ vọng | PASS |

## T009 — build thử `App.UploadFile`

- `go build ./...` (với `frontend/dist` tạm có mặt để qua lỗi embed có sẵn từ trước, không liên quan F-05) → biên dịch thành công, không lỗi type ở `App.UploadFile`, `files` package, `events`/`types` mới thêm.
- `golangci-lint run ./...` → chỉ còn đúng lỗi `typecheck` có sẵn từ trước do thiếu `frontend/dist` (không phải code mới của F-05); không có lỗi lint nào trên file mới/sửa.

## Log tổng kết `go test ./...`

```
ok  	sora-agent-studio/core/internal/connections	0.064s
ok  	sora-agent-studio/core/internal/converter	0.006s
ok  	sora-agent-studio/core/internal/database	0.028s
ok  	sora-agent-studio/core/internal/files	0.007s
ok  	sora-agent-studio/core/internal/history	0.006s
ok  	sora-agent-studio/core/internal/parser	0.014s
ok  	sora-agent-studio/core/internal/settings	0.007s
?   	sora-agent-studio/core/pkg/events	[no test files]
?   	sora-agent-studio/core/pkg/types	[no test files]
FAIL	sora-agent-studio/core [setup failed: main.go embed frontend/dist — lỗi có sẵn từ trước, không liên quan F-05, xác nhận bằng git stash]
```

## Ghi chú

- Không cần chụp ảnh giao diện: F-05 chỉ thuộc phạm vi BE (IPC + DB + event), chưa có FE tiêu thụ (thuộc F-06).
