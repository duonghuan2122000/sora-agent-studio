# Wiki note: N-03 — Hợp đồng event khung

- Đã tạo `app/core/pkg/events/events.go` (package `events`, const `ExampleEvent = "example:event"`, comment quy ước).
- Đã tạo `app/ui/src/shared/events.ts` (const `EXAMPLE_EVENT = "example:event"`, comment quy ước tương ứng).
- Quy ước mới (ghi trong comment của chính 2 file, nguồn thật nằm ở đó):
  - Go: tên hằng số PascalCase; TS: UPPER_SNAKE_CASE.
  - Giá trị chuỗi event dạng `"domain:action"`.
  - Không hard-code chuỗi event ở nơi gọi EventsEmit/EventsOn — luôn dùng hằng số.
  - Thêm hằng số mới phải đồng bộ cả hai file (cùng giá trị chuỗi).
- Kiểm tra: `go build ./pkg/...` pass (scope đúng thư mục N-03 đụng tới); `go build ./...` toàn repo fail từ trước N-03 do thiếu `app/ui/frontend/dist` (lỗi tiền tồn tại, không phải do N-03 — build Wails thật cần `wails build`/`npm run build` trước). `npx vue-tsc --noEmit` pass không lỗi.
- Trang wiki nên cập nhật: `wiki/pages/kien-truc-ky-thuat.md` (mục quy ước event/type dùng chung IPC) — bổ sung đường dẫn 2 file thật và tóm tắt quy ước trên.
- Bằng chứng: `.specify/specs/N-03/evidence/go-build.log`, `.specify/specs/N-03/evidence/vue-tsc.log`.
