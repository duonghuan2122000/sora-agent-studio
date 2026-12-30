# Tasks: T-07 — Tuỳ chọn bật/tắt thông báo khi có câu trả lời mới

- [X] T001 Sửa `notifyIfHidden` trong `app/core/app.go`: bỏ qua khi `a.settings.Get("notifications_enabled") == "false"`
- [X] T002 [P] Viết test trong `app/core/app_test.go`: tắt tuỳ chọn + cửa sổ ẩn → notifier không được gọi; mặc định (chưa cấu hình) + cửa sổ ẩn → vẫn gọi
- [X] T003 Tạo `app/ui/src/composables/useNotificationSettings.ts`: `enabled`, `refresh()`, `setEnabled(value)` qua `GetSetting`/`SaveSetting` key `notifications_enabled`
- [X] T004 Thêm checkbox "Thông báo khi có câu trả lời mới" vào tab Prompt & Instruction trong `app/ui/src/views/CaiDatView.vue`, gọi `refresh()` khi mount, `setEnabled` khi đổi
- [X] T005 [P] Viết `app/ui/src/composables/useNotificationSettings.spec.ts` + thêm test trong `app/ui/src/views/CaiDatView.spec.ts` (hiện checkbox, đổi trạng thái → gọi đúng `SaveSetting`)
- [X] T006 Chạy `go build -tags gtk3 ./...`, `go test -tags gtk3 ./...`, `vitest run`, `vue-tsc --noEmit`, `eslint .`; ghi `.specify/specs/T-07/evidence/testcases.md`
