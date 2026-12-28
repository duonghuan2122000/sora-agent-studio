# Danh sách Task: State lỗi thật cho câu hỏi trong màn Hỏi đáp

**Mã PBI**: X-02
**Nguồn**: plan.md, spec.md

## Pha 3: User Story 1 — Thẻ lỗi thật + Thử lại đúng câu hỏi (Ưu tiên: P1)

**Mục tiêu**: gửi câu hỏi thất bại hiện đúng loại thẻ lỗi (mạng/không xác định) thay vì chữ lỗi trần; "Thử lại" gửi lại đúng câu hỏi, không tạo bong bóng trùng.
**Tiêu chí kiểm thử độc lập**: `vitest run src/composables/useChat.spec.ts src/views/HoiDapView.spec.ts`.

- [X] T001 [US1] Thêm hàm thuần `classifyChatError(message: string): 'network' | 'unknown'` trong `app/ui/src/composables/useChat.ts` (chuỗi con "hết thời gian chờ"/"không kết nối được" → `network`, còn lại → `unknown`).
- [X] T002 [US1] Trong `useChat.ts`, tách thân `try/catch` gọi `SendMessage` của `send()` thành hàm nội bộ `doSend(text: string, fileID: number, isRetry: boolean)`: khi lỗi, set `error.value` + `errorKind.value = classifyChatError(...)`, lưu `lastFailed.value = { text, fileID }`; `isRetry=false` thì `send()` vẫn push bong bóng câu hỏi như cũ trước khi gọi `doSend`, `isRetry=true` thì không push thêm.
- [X] T003 [US1] Thêm `errorKind = ref<'network' | 'unknown' | null>(null)` và `lastFailed = ref<{ text: string; fileID: number } | null>(null)` trong `useChat.ts`; reset cả `error`/`errorKind` về `null` ở đầu `send()` (đã có dòng `error.value = null`, thêm `errorKind.value = null`).
- [X] T004 [US1] Thêm hàm `retry()` trong `useChat.ts`: nếu `lastFailed.value` rỗng hoặc đang `sending` thì không làm gì; ngược lại reset `error`/`errorKind` rồi gọi `doSend(lastFailed.value.text, lastFailed.value.fileID, true)`.
- [X] T005 [US1] Export thêm `errorKind`, `retry` ở cuối `useChat.ts` (giữ nguyên `error` cho tương thích — vẫn dùng làm `message` truyền vào `SoraChatErrorCard`).
- [X] T006 [US1] Sửa `app/ui/src/views/HoiDapView.vue`: import `SoraChatErrorCard`, lấy thêm `errorKind, retry` từ `useChat`; thay `<div v-if="chatError" class="sora-hoi-dap__chat-error">{{ chatError }}</div>` bằng `<SoraChatErrorCard v-if="errorKind" :kind="errorKind" :message="chatError ?? undefined" @retry="retry" />`.
- [X] T007 [P] [US1] Thêm test trong `app/ui/src/composables/useChat.spec.ts`: lỗi chứa "không kết nối được" → `errorKind.value === 'network'`; lỗi khác → `'unknown'`; `retry()` gọi lại `SendMessage` với đúng text/fileID đã lưu, không thêm message user mới trong `messages.value`; `retry()` thành công → `errorKind.value === null` và có message assistant mới.
- [X] T008 [P] [US1] Thêm/sửa test trong `app/ui/src/views/HoiDapView.spec.ts`: `SendMessage` reject với lỗi mạng → hiện `.sora-chat-error-card--network`; reject lỗi khác → hiện `.sora-chat-error-card--unknown`; bấm nút "Thử lại" (`.sora-chat-error-card__retry`) khi `SendMessage` đã resolve thành công ở lần gọi tiếp theo → thẻ lỗi biến mất, không có thêm `.sora-chat-bubble` câu hỏi trùng lặp.

## Pha cuối: Polish & Cross-cutting

- [X] T009 Chạy `vue-tsc --noEmit`, `eslint .`, `vitest run` toàn bộ — log vào `.specify/specs/X-02/evidence/vitest.txt`.
- [X] T010 Cập nhật doc-comment đầu `useChat.ts` nhắc thêm hành vi phân loại lỗi + retry (X-02).

## Sơ đồ phụ thuộc

Tuần tự T001→T006 (cùng sửa `useChat.ts`/`HoiDapView.vue`), T007/T008 chạy song song sau T006, Pha cuối sau cùng. Không có User Story 2 — hạng mục không chia nhỏ được nữa trong ngân sách 3 giờ của dòng lộ trình X-02.

## Chiến lược triển khai

MVP = toàn bộ User Story 1. Thứ tự: BE không cần sửa (dùng chuỗi lỗi có sẵn) → FE (T001-T008) → Polish (T009-T010).
