# Danh sách task: U-06

- [x] T001 Thêm `app/core/pkg/types/types.go`: `UpdateCheckResult{Available, Version, DownloadURL}`
- [x] T002 Thêm `app/core/pkg/events/events.go`: `UpdateAvailable = "update:available"`
- [x] T003 Tạo `app/core/update.go`: hàm thuần `mapUpdateCheck(rel *updater.Release, err error) (types.UpdateCheckResult, bool, error)`
- [x] T004 Tạo `app/core/update_test.go`: test 3 case (có bản mới/không có/lỗi) cho `mapUpdateCheck`
- [x] T005 Sửa `app/core/app.go`: thêm method `CheckForUpdate()` gọi `a.app.Updater.Check` + `mapUpdateCheck`, emit `events.UpdateAvailable` khi cần
- [x] T006 Thêm `app/ui/src/shared/types.ts`: `UpdateCheckResult`
- [x] T007 Thêm `app/ui/src/shared/events.ts`: `UPDATE_AVAILABLE`
- [x] T008 Chạy `go build ./...` + `go test -tags gtk3 ./...` trong `app/core`
- [x] T009 Chạy `vue-tsc --noEmit` + `eslint .` trong `app/ui`
- [x] T010 Ghi bằng chứng vào `.specify/specs/U-06/evidence/summary.md`
