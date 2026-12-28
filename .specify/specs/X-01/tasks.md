# Tasks: X-01 Context-usage thật

- [ ] T001 Thêm `ContextUsage`, `ChatReply` vào `app/core/pkg/types/types.go`
- [ ] T002 [P] Thêm `EstimateTokens` + parse `usage.total_tokens` (optional) trong `app/core/internal/llm/llm.go`, trả kèm usage qua kiểu kết quả mới của `Chat`
- [ ] T003 Sửa `App.SendMessage` trong `app/core/app.go` trả về `types.ChatReply` (used cộng dồn toàn bộ chatHistory+reply, total = hằng số mặc định), không đổi logic ghép chatHistory đã có
- [ ] T004 Test Go: `app/core/app_test.go` — chat vài lượt giả lập → `used` tăng đúng cộng dồn, không giảm
- [ ] T005 [P] Thêm `ContextUsage`, `ChatReply` vào `app/ui/src/shared/types.ts`
- [ ] T006 Sửa `app/ui/src/composables/useChat.ts` dùng `ChatReply`, expose `contextUsage` ref cập nhật sau mỗi lượt
- [ ] T007 Sửa `app/ui/src/views/HoiDapView.vue` dùng `contextUsage` thật từ `useChat` thay mock `{ used: 24500, total: 100000 }`
- [ ] T008 Cập nhật `app/ui/src/composables/useChat.spec.ts` và `app/ui/src/views/HoiDapView.spec.ts` theo contract `ChatReply` mới
- [ ] T009 Chạy `go test ./...`, `vitest run`, `vue-tsc --noEmit`, `golangci-lint run`, `eslint .`; ghi log tóm tắt vào `.specify/specs/X-01/evidence/test-summary.txt`
