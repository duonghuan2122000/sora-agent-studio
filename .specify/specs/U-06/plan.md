# Kế hoạch triển khai: U-06 — IPC kiểm tra cập nhật

## File sẽ thêm/sửa

- `app/core/pkg/types/types.go` — thêm `UpdateCheckResult{Available bool, Version string, DownloadURL string}`.
- `app/core/pkg/events/events.go` — thêm `UpdateAvailable = "update:available"`, payload dùng lại `UpdateCheckResult`.
- `app/core/app.go` — thêm method `CheckForUpdate() (types.UpdateCheckResult, error)`: gọi `a.app.Updater.Check(ctx)`; nếu có release mới → map sang `UpdateCheckResult{Available: true, Version, DownloadURL}`, emit `events.UpdateAvailable`; nếu `rel == nil, err == nil` → `UpdateCheckResult{Available: false}`, không emit; nếu lỗi → trả lỗi nguyên văn.
- `app/core/app_test.go` hoặc file test mới `app/core/update_test.go` — test 3 case bằng cách tạm thời không thể mock `a.app.Updater` thật dễ (cần `*application.App` thật) → kiểm tra logic map kết quả bằng hàm con tách riêng, dễ test độc lập (xem quyết định bên dưới).
- `app/ui/src/shared/types.ts` — thêm `UpdateCheckResult` khớp field.
- `app/ui/src/shared/events.ts` — thêm `UPDATE_AVAILABLE = "update:available"`.
- `.specify/specs/U-06/evidence/summary.md`.

## Quyết định kỹ thuật chính

1. Tách logic map `*updater.Release`/`error` → `types.UpdateCheckResult` + có emit hay không thành một hàm thuần `mapUpdateCheck(rel *updater.Release, err error) (types.UpdateCheckResult, bool, error)` (trả thêm `bool` = có nên emit không) trong `internal/update` (hoặc file riêng `app/core/update.go`) — để unit test không cần dựng `*application.App` thật/giả `Updater`.
2. `CheckForUpdate()` trên `App` chỉ gọi `a.app.Updater.Check(ctx)` rồi gọi hàm thuần ở trên, emit nếu cần — giữ method IPC mỏng, logic test được nằm ở hàm con.
3. `DownloadURL` lấy từ `rel.Metadata["github.asset.url"]` (đã xác nhận field này do provider GitHub của `app.Updater` set — đọc source ở `U-04`/`U-05`).
4. Không thêm polling/`CheckInterval` — đúng phạm vi đã giới hạn trong spec.

## Rủi ro / điểm cần chú ý

- `a.app`/`a.app.Updater` có thể nil trong môi trường test không khởi tạo qua `application.New` — `CheckForUpdate()` phải check nil giống pattern `emitChatStreamChunk` đã có, trả lỗi rõ ràng thay vì panic.
