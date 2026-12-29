# Tasks: V-07 — Resize width panel xem file

- [x] T001 `app/ui/src/views/HoiDapView.vue`: thêm `insightWidth` ref + hằng min/max, resize handle + xử lý mousedown/mousemove/mouseup, bind width vào `aside`, sửa CSS `.sora-hoi-dap__insight` (bỏ width cố định, thêm min/max-width, `position: relative`)
- [x] T002 [P] `app/ui/src/views/HoiDapView.spec.ts`: test kéo handle đổi width đúng theo chiều kéo; test kéo vượt min/max bị chặn đúng giới hạn; test đóng/mở panel khác trong cùng phiên vẫn giữ width đã chỉnh
- [x] T003 Chạy `vue-tsc --noEmit` + `vitest run` (app/ui), chụp bằng chứng vào `.specify/specs/V-07/evidence/testcases.md`
