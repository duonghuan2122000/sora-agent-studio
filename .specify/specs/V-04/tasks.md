# Tasks: V-04 — Nút tải file .md cho mọi khối markdown

- [X] T001 BE: thêm `ExportMarkdownContent(content, defaultName string) error` trong `app/core/app.go`, tái dùng `writeMarkdownToPath` đã có (giống `ExportMarkdownFile` nhưng không gọi `GetOrConvert`)
- [X] T002 BE: test ghi file (`TestWriteMarkdownToPath` đã có sẵn trong `app_export_test.go`, dùng chung `writeMarkdownToPath` cho cả `ExportMarkdownFile`/`ExportMarkdownContent`) — không cần thêm test trùng
- [X] T003 BE: chạy `wails3 generate bindings` sinh lại `app/ui/bindings/sora-agent-studio/core/app.ts` có `ExportMarkdownContent`
- [X] T004 [P] FE: thêm hàm `looksLikeMarkdown(content: string): boolean` trong `app/ui/src/views/HoiDapView.vue` (regex heading/bảng/danh sách/in đậm)
- [X] T005 [P] FE: thêm hàm `downloadMarkdownContent(content: string)` gọi `ExportMarkdownContent` trong `app/ui/src/views/HoiDapView.vue`
- [X] T006 FE: thêm nút "Tải file .md" trong nhánh `v-if="m.role === 'assistant'"` (plain text, dòng ~247 `HoiDapView.vue`), điều kiện `looksLikeMarkdown(m.content) && !(sending && i === messages.length - 1)`
- [X] T007 FE: test `app/ui/src/views/HoiDapView.spec.ts` — nút hiện khi nội dung có markdown + đã hoàn tất; không hiện khi text thuần không có cú pháp markdown
- [X] T008 FE: test hồi quy `app/ui/src/views/HoiDapView.spec.ts` — khối `markdownFile` (D-05, test V-02 đã có) vẫn hiện/tải đúng như trước, không bị ảnh hưởng bởi T006
- [X] T009 Build/test: `go build`/`go test -tags gtk3 ./...` (app/core) pass; `vue-tsc --noEmit` pass; `vitest run` 29 file/147 test pass (app/ui) — log tổng kết trong `.specify/specs/V-04/evidence/testcases.md`
