# Tasks: S-05 — Tải danh sách model

- [ ] T001 Thêm `RemoteModel` vào `app/core/pkg/types/types.go` và `app/ui/src/shared/types.ts`
- [ ] T002 Tách `buildAuthenticatedRequest` dùng chung, thêm `ListRemoteModels` vào `app/core/internal/connections/connections.go` (parse OpenAI `data[].id` và Ollama `models[].name`)
- [ ] T003 [P] Unit test Go `TestListRemoteModelsOpenAIFormat`, `TestListRemoteModelsOllamaFormat`, `TestListRemoteModelsInvalidResponse` trong `app/core/internal/connections/connections_test.go`
- [ ] T004 Thêm binding `ListRemoteModels` vào `app/core/app.go`
- [ ] T005 Thêm `listRemoteModels` vào `app/ui/src/composables/useConnections.ts`
- [ ] T006 FE: thêm nút "Tải danh sách model" + bảng editable (mã model, tên hiển thị sửa được, nút "Chọn") vào `app/ui/src/views/CaiDatView.vue`
- [ ] T007 Chạy `go test ./...`, `vitest run`, `vue-tsc --noEmit`, ghi log tóm tắt vào `.specify/specs/S-05/evidence/test-summary.md`
