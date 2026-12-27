# Kế hoạch triển khai: N-03 — Hợp đồng event khung

File thêm/sửa:
- `app/core/pkg/events/events.go` (mới) — package `events`, 1 const `ExampleEvent = "example:event"`, comment quy ước.
- `app/ui/src/shared/events.ts` (mới) — 1 const `EXAMPLE_EVENT = "example:event"`, comment quy ước tương ứng.

Quyết định kỹ thuật chính:
- Giá trị chuỗi event dùng namespacing `domain:action` (vd `app:ready`, `conversation:created`) để tránh đụng tên.
- Go: export const bằng PascalCase; TS: export const bằng UPPER_SNAKE_CASE — cùng giá trị string để hai phía dễ đối chiếu khi debug qua devtools/log.
- Không tạo `pkg/events` package con nào khác, không thêm dependency.

Rủi ro/BR liên quan: không có — đây là file khung, chưa có logic nghiệp vụ nào phụ thuộc BR cụ thể trong `docs/nghiep-vu.md`.
