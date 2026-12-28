# Tasks: M-08 — Hỏi đáp tự do nối LLM thật

- [ ] T001 Thêm `llm.ChatMessage`, `llm.Chat` trong `app/core/internal/llm/llm.go`
- [ ] T002 [P] Test `app/core/internal/llm/llm_test.go` (thành công/lỗi HTTP/JSON hỏng)
- [ ] T003 Thêm `ErrNoDefault`, `GetDefault()` trong `app/core/internal/connections/connections.go`
- [ ] T004 [P] Test `GetDefault` trong `app/core/internal/connections/connections_test.go`
- [ ] T005 Thêm IPC `SendMessage` trong `app/core/app.go`
- [ ] T006 Test use-case `SendMessage` trong `app/core/app_test.go`
- [ ] T007 Composable `app/ui/src/composables/useChat.ts`
- [ ] T008 [P] Test composable `app/ui/src/composables/useChat.spec.ts` (mock IPC layer)
- [ ] T009 Nối `HoiDapView.vue` dùng `useChat()` thay mock
- [ ] T010 Cập nhật `app/ui/src/views/HoiDapView.spec.ts` cho luồng thật
- [ ] T011 Chạy `go test ./...`, `golangci-lint run`, `vitest run`, `vue-tsc --noEmit`, `eslint .`; ghi log bằng chứng vào `.specify/specs/M-08/evidence/`
