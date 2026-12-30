# Kế hoạch: T-06 — FE tự focus đúng hội thoại khi click OS notification

## File thêm/sửa

- `app/ui/src/composables/useFocusConversation.ts` (mới): `useFocusConversation()` — `Events.On(FOCUS_CONVERSATION, ...)`, gọi `openFromHistory(payload.conversationId)` (tái dùng `useConversationHistory`, R-15) rồi `router.push('/hoi-dap')` nếu chưa ở đó; `onUnmounted` để tự huỷ đăng ký.
- `app/ui/src/components/AppShell.vue`: gọi `useFocusConversation()` trong `setup` — mounted toàn cục (giống `useAppUpdate`/`useConversationHistory`), không phụ thuộc màn đang mở (FR-001).
- `app/ui/src/composables/useFocusConversation.spec.ts` (mới): mock `@wailsio/runtime` + `vue-router`, test gọi `openFromHistory` đúng `conversationId` + điều hướng route.
- `app/ui/src/components/AppShell.spec.ts`: thêm 1 test tích hợp (mount AppShell+HoiDapView qua router thật) — emit `FOCUS_CONVERSATION` từ màn Cài đặt → chuyển `/hoi-dap` + `GetConversation` gọi đúng id.

## Quyết định kỹ thuật

- Không tạo state/luồng mở hội thoại mới — tái dùng nguyên `pendingConversationId`/`pendingNonce`/`openFromHistory` đã có (R-15), `HoiDapView` đã watch sẵn `pendingNonce` để `loadConversation`. `useFocusConversation` chỉ là 1 nguồn gọi khác tới cùng hàm `openFromHistory`.
- Đặt composable trong `AppShell.vue` (không phải `HoiDapView.vue`) — đúng vị trí "mounted toàn cục" đã dùng cho `useConversationHistory`/`useAppUpdate` (comment R-15/U-07 trong file), để FR-001 (lắng nghe suốt vòng đời, không phụ thuộc màn đang mở) đúng ngay cả khi đang ở Cài đặt.

## Rủi ro

- `T-05` chưa nối click thật trên OS notification (ghi nhận ở T-05) nên `FOCUS_CONVERSATION` hiện chưa có nơi nào phát thật ngoài test — composable này đã sẵn sàng, tự chạy đúng khi `T-05` nối xong click thật, không cần sửa gì thêm ở đây.
