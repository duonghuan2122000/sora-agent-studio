# Tasks: M-03 — Khối các bước AI đang xử lý

- [x] T001 Tạo `app/ui/src/components/ProcessingSteps.vue` với props `steps: { label: string; status: 'done'|'doing'|'pending' }[]`, state toggle mở/thu gọn, icon theo trạng thái, tiêu đề động (Đang xử lý… / Đã xử lý qua N bước)
- [x] T002 Thêm style scoped (BEM `sora-processing-steps` hoặc class cục bộ, tái dùng animation xoay từ `app/ui/src/components/sora-spinner/sora-spinner.scss`)
- [x] T003 Viết test `app/ui/src/components/ProcessingSteps.spec.ts`: render đủ 3 trạng thái icon đúng, toggle mở/thu gọn khi click tiêu đề, tiêu đề đổi theo có/không bước doing
- [x] T004 Chạy `vitest run` cho test mới, ghi log tóm tắt vào `.specify/specs/M-03/evidence/vitest-summary.txt`
- [x] T005 Chạy `eslint .` và `vue-tsc --noEmit` trong `app/ui`, ghi log tóm tắt vào `.specify/specs/M-03/evidence/lint-typecheck-summary.txt`
