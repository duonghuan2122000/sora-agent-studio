# Tasks: T-06 — FE tự focus đúng hội thoại khi click OS notification

- [X] T001 Tạo `app/ui/src/composables/useFocusConversation.ts`: `Events.On(FOCUS_CONVERSATION, ...)` gọi `openFromHistory` + điều hướng `/hoi-dap`
- [X] T002 Gọi `useFocusConversation()` trong `app/ui/src/components/AppShell.vue`
- [X] T003 [P] Viết `app/ui/src/composables/useFocusConversation.spec.ts`: emit `FOCUS_CONVERSATION` → `openFromHistory`/`pendingNonce` đúng, điều hướng route đúng khi không ở `/hoi-dap`
- [X] T004 [P] Thêm test tích hợp trong `app/ui/src/components/AppShell.spec.ts`: mount AppShell từ màn Cài đặt → emit `FOCUS_CONVERSATION` → chuyển `/hoi-dap` + `GetConversation` gọi đúng id
- [X] T005 Chạy `vitest run`, `vue-tsc --noEmit`, `eslint .`; ghi `.specify/specs/T-06/evidence/testcases.md`
