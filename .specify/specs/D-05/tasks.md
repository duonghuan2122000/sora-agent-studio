# tasks.md — D-05

- [x] T001 Thêm `writeMarkdownToPath(path, content string) error` + `ExportMarkdownFile(fileID int64, defaultName string) error` trong `app/core/app.go`
- [x] T002 [P] Thêm test `TestWriteMarkdownToPath` trong `app/core/app_export_test.go`
- [x] T003 Thêm tay binding `GetOrConvert`, `ExportMarkdownFile` trong `app/ui/wailsjs/go/main/App.d.ts` và `App.js`
- [x] T004 Thêm nhận diện ý định markdown + gọi `GetOrConvert` trong `app/ui/src/composables/useChat.ts` (nhận `sessionFiles` làm tham số)
- [x] T005 [P] Thêm test `useChat.spec.ts` cho luồng hỏi markdown (có file done, không có file done, GetOrConvert lỗi)
- [x] T006 Render khối trả lời markdown + nút "Tải file .md" trong `app/ui/src/views/HoiDapView.vue`, nối `sessionFiles` vào `useChat`
- [x] T007 Chạy `go test ./...`, `vitest run`, lưu log vào `.specify/specs/D-05/evidence/test.log`, trích dòng tổng kết
