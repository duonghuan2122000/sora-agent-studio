# Tasks: R-08

- [x] T001 Thêm dependency `marked` + `dompurify` vào `app/ui/package.json` (npm install)
- [x] T002 Thêm hàm `renderMarkdown` và render markdown có điều kiện theo `role` trong `app/ui/src/views/HoiDapView.vue`
- [x] T003 Thêm SCSS tối thiểu cho `.sora-hoi-dap__markdown` trong `app/ui/src/views/HoiDapView.vue`
- [x] T004 Viết test `HoiDapView.spec.ts`: markdown thật cho assistant, text thô cho user, sanitize XSS
- [x] T005 Chạy `vue-tsc --noEmit`, `eslint`, `vitest run` — ghi log vào `.specify/specs/R-08/evidence/vitest-hoidapview.log`
