# Danh sách task: V-02

- [x] T001 Sửa `app/ui/src/views/HoiDapView.vue`: import `SoraMarkdownPreview`, thay `<pre>` của khối `markdownFile` bằng `<sora-markdown-preview :source="...">`
- [x] T002 Thêm test trong `app/ui/src/views/HoiDapView.spec.ts`: markdown file render qua component (heading hiện đúng thẻ), nút tải vẫn gọi `ExportMarkdownFile`, nhánh lỗi giữ nguyên
- [x] T003 Chạy `vue-tsc --noEmit` + `eslint .` + `vitest run` trong `app/ui`
- [x] T004 Ghi bằng chứng vào `.specify/specs/V-02/evidence/summary.md`
