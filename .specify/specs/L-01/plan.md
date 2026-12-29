# Kế hoạch triển khai: L-01 — Log request/response gửi LLM

**Chế độ**: gọn (BE, 1 làn, 2h)

## File thêm/sửa

- `app/core/internal/llm/logger.go` (mới): `SetLogDir(dir string) error` (mở/tạo file `llm.log` append trong `dir`, lưu `*os.File` package-level), `logExchange(baseURL, model string, messages []ChatMessage, content string, usageTokens int64, callErr error)` — ghi 1 dòng JSON (`encoding/json` + ghi thủ công `\n`, không cần thư viện logging ngoài). Khi chưa gọi `SetLogDir` (vd trong test khác không liên quan) → no-op, không lỗi.
- `app/core/internal/llm/llm.go`: gọi `logExchange(...)` ở cuối `Chat` và `ChatStream`, cả nhánh thành công lẫn nhánh lỗi (trước mỗi `return`) — tái dùng 1 hàm chung, không viết log rải rác nhiều chỗ.
- `app/core/app.go`: trong `ServiceStartup`, sau khi có `appStorageDir()`, gọi `llm.SetLogDir(filepath.Join(storageDir, "logs"))` — lỗi tạo thư mục log thì chỉ log cảnh báo ra console, không chặn app khởi động (logging là phụ, không phải tính năng cốt lõi).
- `app/core/internal/llm/logger_test.go` (mới): test `logExchange` ghi đúng 1 dòng JSON chứa messages/model/content; test ghi log khi có lỗi (callErr != nil) vẫn ra 1 dòng, field lỗi đúng; test gọi nhiều lần → nhiều dòng riêng biệt (không ghi đè).

## Quyết định kỹ thuật

- 1 file `llm.log` duy nhất, mỗi lần gọi LLM append 1 dòng JSON (JSON Lines) — đơn giản hơn 1 file riêng mỗi lần gọi, dễ `tail -f`/grep khi debug, không cần quản lý nhiều file con.
- Không dùng thư viện logging ngoài (zap/logrus...) — chỉ 1 dòng JSON/lần, `encoding/json` stdlib đủ dùng (ponytail: rung 3 "stdlib" thắng).
- Không thêm setting bật/tắt (FR-005 trong spec) — giữ đơn giản, log luôn bật.
- Không rotate/giới hạn dung lượng (ngoài phạm vi theo spec).

## Rủi ro

- Ghi file đồng thời từ nhiều goroutine (nếu sau này có gọi LLM song song) → dùng `sync.Mutex` quanh ghi file trong `logger.go`.
- Thư mục log không tạo được (quyền, đĩa đầy) → không chặn luồng chat chính, chỉ bỏ qua ghi log lần đó.
