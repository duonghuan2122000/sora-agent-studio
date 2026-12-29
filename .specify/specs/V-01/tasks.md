# Danh sách task: V-01

- [x] T001 Tạo `app/ui/src/components/sora-markdown-preview/sora-markdown-preview.vue`: prop `source`, sanitize bằng `DOMPurify.sanitize(marked.parse(source, { async: false }))`
- [x] T002 Tạo `app/ui/src/components/sora-markdown-preview/sora-markdown-preview.scss`: style BEM dùng biến có sẵn
- [x] T003 Tạo `app/ui/src/components/sora-markdown-preview/sora-markdown-preview.spec.ts`: test heading/bold/list/table, test sanitize script/onerror, test rỗng
- [x] T004 Chạy `vue-tsc --noEmit` + `eslint .` + `vitest run` trong `app/ui`
- [x] T005 Ghi bằng chứng vào `.specify/specs/V-01/evidence/summary.md`
