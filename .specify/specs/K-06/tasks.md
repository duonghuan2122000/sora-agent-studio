# Danh sách task: K-06

- [x] T001 Thêm `CrawledPage` + field `ChatReply.CrawledPage` trong `app/core/pkg/types/types.go`
- [x] T002 Mirror sang `app/ui/src/shared/types.ts`
- [x] T003 Sửa `app/core/app.go`: `buildURLContextMessages` trả thêm `*types.CrawledPage`; `SendMessage` gán vào reply
- [x] T004 Cập nhật `app/core/app_test.go`: assert `reply.CrawledPage` ở test crawl thành công đã có
- [x] T005 Sửa `app/ui/src/composables/useChat.ts`: `ChatMessage.crawledPage`, gắn khi splice message
- [x] T006 Sửa `app/ui/src/views/HoiDapView.vue`: nhánh hiển thị khối `crawledPage` tái dùng `sora-tabs`+`sora-markdown-preview`
- [x] T007 Thêm test trong `app/ui/src/views/HoiDapView.spec.ts`: mock `SendMessage` trả `crawledPage`, assert hiện khối + toggle
- [x] T008 Chạy `go build/test/vet -tags gtk3 ./...` + `golangci-lint` (app/core) và `vue-tsc --noEmit` + `eslint .` + `vitest run` (app/ui)
- [x] T009 Ghi bằng chứng vào `.specify/specs/K-06/evidence/summary.md`
