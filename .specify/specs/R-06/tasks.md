# Tasks — R-06

- [x] T001 Thêm migration `app/core/database/migrations/0008_model_connections_available_models.sql`
- [x] T002 Thêm field `AvailableModels` vào `app/core/pkg/types/types.go` và
      `availableModels` vào `app/ui/src/shared/types.ts`
- [x] T003 Sửa `app/core/internal/connections/connections.go`: `List()` đọc, `Save()` ghi cột
      `available_models` (JSON)
- [x] T004 [P] Sửa `app/ui/src/views/CaiDatView.vue`: nạp lại `availableModels` khi sửa kết
      nối, giữ lại khi lưu
- [x] T005 Test: `go test ./internal/connections/...` (pass sẵn, không cần sửa vì hành vi cũ
      vẫn tương thích)
- [x] T006 Test: thêm case trong `app/ui/src/views/CaiDatView.spec.ts` — sửa kết nối đã lưu
      hiện lại bảng model mà không gọi lại `ListRemoteModels`
- [x] T007 Bằng chứng: ghi `evidence/test-summary.md` (log `go test`, `vitest run`, `eslint`)
