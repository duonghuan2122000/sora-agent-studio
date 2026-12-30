# Tasks: K3-05 — Xác nhận FE hiện banner lỗi crawl

- [X] T001 Đọc `app/ui/src/composables/useChat.spec.ts` hiện có, xác định chỗ chèn test mới không trùng lặp test đã có (vd test K3-03 đã có sẵn 1 case lỗi crawl thật)
- [X] T002 Thêm test `'lỗi crawl không để lại bong bóng trả lời giả (K3-05)'` trong `app/ui/src/composables/useChat.spec.ts`: mock `SendMessage` reject lỗi crawl → assert `chat.messages.value` không có message nào cho câu hỏi vừa gửi (độ dài mảng không tăng do message lỗi), `chat.error.value`/`chat.errorKind.value` được set
- [X] T003 Chạy `npx vitest run src/composables/useChat.spec.ts` trong `app/ui`, xác nhận test mới pass và không hồi quy test cũ
- [X] T004 Không cần sửa code — hành vi đã đúng sẵn (không có sai khác)
- [X] T005 Gộp bằng chứng vào `.specify/specs/K3-05/evidence/testcases.md`: input/expected/actual/pass-fail + log tổng kết `vitest run`
