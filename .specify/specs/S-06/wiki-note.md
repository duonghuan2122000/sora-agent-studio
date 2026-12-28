# S-06 — BE app_settings + IPC GetSetting/SaveSetting

(Chạy ở chế độ `--batch`: không sửa `docs/lo-trinh.md` / `wiki/`, chỉ ghi note này để gộp sau.)

## Đã làm

- Migration `app/core/database/migrations/0003_app_settings.sql`: bảng `app_settings`
  (`key` PK, `value`, `updated_at`), seed `INSERT OR IGNORE` giá trị mặc định cho
  `system_prompt` khi DB rỗng.
- Package `app/core/internal/settings/`: `Repository` với `Get(key) (string, error)`
  (trả về rỗng nếu key chưa tồn tại, không lỗi) và `Save(key, value string) error`
  (upsert qua `ON CONFLICT`).
- Bind IPC trên `App` (`app/core/app.go`): `GetSetting(key string) (string, error)`,
  `SaveSetting(key, value string) error`. Khởi tạo `a.settings = settings.New(db)` trong
  `startup()`.
- Unit test `app/core/internal/settings/settings_test.go`: giá trị mặc định
  `system_prompt` có sẵn khi DB rỗng, get key không tồn tại trả rỗng, save + get lại,
  save ghi đè giá trị cũ. `go test ./internal/... ./pkg/...` pass, `golangci-lint run`
  0 issues.

## Quyết định tự chọn

- Nội dung `system_prompt` mặc định (tiếng Việt, ngắn gọn, theo đúng 4 nhóm năng lực
  cốt lõi ở `docs/nghiep-vu.md`):

  > Bạn là trợ lý AI của Sora Agent Studio. Nhiệm vụ của bạn là giúp người dùng đọc,
  > chuyển đổi (sang Markdown) và phân tích nội dung từ file PDF, Word, Excel, rồi trả
  > lời câu hỏi dựa trên nội dung đó một cách chính xác, ngắn gọn, có trích dẫn nguồn
  > khi phù hợp. Nếu không chắc hoặc thiếu dữ liệu, hãy nói rõ thay vì suy đoán.

- Không thêm type/event dùng chung mới ở `types.go`/`events.go` vì `GetSetting`/
  `SaveSetting` chỉ dùng kiểu nguyên thuỷ `string`.
- Số thứ tự migration dùng `0003` (chưa trùng `0001`, `0002`; M-07 chạy song song có
  thể cũng cần số tiếp theo — không đụng file của M-07).

## Không làm được / bỏ qua

- `go build ./...` ở gốc `app/core` lỗi do thiếu `app/ui/frontend/dist` (scaffold Wails
  chưa build frontend) — lỗi có sẵn từ trước, không liên quan đến S-06. Đã build/test
  riêng `./internal/...` và `./pkg/...` để xác nhận package mới pass.
