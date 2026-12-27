# Tasks: N-03 — Hợp đồng event khung

- [x] T001 Tạo `app/core/pkg/events/events.go`: package `events`, const ví dụ `ExampleEvent = "example:event"`, comment quy ước (đặt tên PascalCase, giá trị `domain:action`, đồng bộ với events.ts khi thêm mới)
- [x] T002 [P] Tạo `app/ui/src/shared/events.ts`: const ví dụ `EXAMPLE_EVENT = "example:event"`, comment quy ước tương ứng (UPPER_SNAKE_CASE, đồng bộ với events.go)
- [x] T003 Chạy `go build ./pkg/...` trong `app/core`, ghi kết quả vào `.specify/specs/N-03/evidence/go-build.log` (pass; `go build ./...` toàn repo fail từ trước do thiếu `app/ui/frontend/dist`, không liên quan N-03)
- [x] T004 Chạy `npx vue-tsc --noEmit` trong `app/ui`, ghi kết quả vào `.specify/specs/N-03/evidence/vue-tsc.log` (pass, không có lỗi)
