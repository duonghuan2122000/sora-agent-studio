# Tasks: G-02 — Ẩn "Lịch sử hội thoại" ở các màn khác Hỏi đáp

- [X] T001 Bọc khối "Lịch sử hội thoại" (`__section-label` + `__history`) trong `app/ui/src/components/AppShell.vue` bằng `<template v-if="isHoiDap">` (tái dùng computed đã có từ G-01)
- [X] T002 Cập nhật test trong `app/ui/src/components/AppShell.spec.ts`: sửa bài test cũ khẳng định hành vi ngược (hiện ở Cài đặt) thành hành vi mới (ẩn ở Cài đặt, hiện lại ở Hỏi đáp); sửa bài test "bấm mục lịch sử" để thao tác từ màn Hỏi đáp thay vì Cài đặt
- [X] T003 Chạy `vitest run` trong `app/ui`, ghi kết quả tổng kết vào `.specify/specs/G-02/evidence/testcases.md`
