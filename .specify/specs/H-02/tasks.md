# Tasks: H-02 — Tiêu đề khung chat theo hội thoại đang mở

- [x] T001 `app/ui/src/views/HoiDapView.vue`: thêm `conversationTitle` computed từ `historyItems`, thay tiêu đề hard-code bằng binding
- [x] T002 [P] `app/ui/src/views/HoiDapView.spec.ts`: test mở hội thoại từ lịch sử → tiêu đề đúng; test phiên mới gửi câu hỏi đầu → tiêu đề đổi theo title vừa tạo
- [x] T003 Chạy `vue-tsc --noEmit` + `vitest run` (app/ui), chụp bằng chứng vào `.specify/specs/H-02/evidence/testcases.md`
