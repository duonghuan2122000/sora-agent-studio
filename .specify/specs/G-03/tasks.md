# Tasks: G-03 — Soát lại layout CaiDatView khớp Settings.dc.html

- [X] T001 Thêm `min-height: 0; overflow-y: auto;` vào `.sora-view--cai-dat` trong `app/ui/src/views/CaiDatView.vue` (R-10 pattern cuộn riêng)
- [X] T002 Thêm test CSS xác nhận quy ước cuộn riêng trong `app/ui/src/views/CaiDatView.layout.spec.ts` (kiểm tra source CSS có `min-height: 0` + `overflow-y: auto` trên `.sora-view--cai-dat`)
- [X] T003 Chạy `vitest run` trong `app/ui`, chụp ảnh xác nhận bố cục (so khớp prototype + cuộn được trên viewport thấp) vào `.specify/specs/G-03/evidence/`, ghi `.specify/specs/G-03/evidence/testcases.md`
