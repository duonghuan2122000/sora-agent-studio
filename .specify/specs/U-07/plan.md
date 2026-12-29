# Kế hoạch triển khai: U-07 — Banner thông báo cập nhật (FE)

## File sẽ thêm/sửa

- `app/ui/src/composables/useAppUpdate.ts` (mới) — singleton (module-level ref, giống `useConversationHistory`): `updateInfo` (`UpdateCheckResult | null`), `dismissed` (bool). `checkForUpdate()` gọi binding `CheckForUpdate()`, bắt lỗi (log, không throw, không set `updateInfo`). `Events.On(UPDATE_AVAILABLE, ev => updateInfo.value = ev.data)`. `dismiss()` set `dismissed = true`.
- `app/ui/src/composables/useAppUpdate.spec.ts` (mới) — mock binding + `@wailsio/runtime`, test 3 case (có cập nhật, không có, lỗi) + test dismiss không hiện lại.
- `app/ui/src/components/sora-update-banner/sora-update-banner.vue` (mới) — props `version`, `downloadUrl`; emit `close`; dùng `sora-button` cho nút "Mở link tải" (mở `downloadUrl` bằng `window.open`, đã có sẵn trong môi trường webview Wails) và nút đóng.
- `app/ui/src/components/sora-update-banner/sora-update-banner.scss` (mới) — theo BEM `sora-update-banner__*`.
- `app/ui/src/components/sora-update-banner/sora-update-banner.spec.ts` (mới) — render props đúng, emit `close` khi bấm nút đóng.
- `app/ui/src/components/AppShell.vue` (sửa) — gọi `useAppUpdate()`, mount `onMounted` → `checkForUpdate()`, render `<sora-update-banner>` khi `updateInfo && !dismissed`.
- `app/ui/src/components/AppShell.spec.ts` (sửa) — mock thêm `CheckForUpdate`/event nếu cần để không vỡ test cũ.
- `.specify/specs/U-07/evidence/summary.md`.

## Quyết định kỹ thuật chính

1. Singleton composable giống `useConversationHistory` (`resetAppUpdate()` export cho test) — không dùng Pinia, đúng quy ước dự án.
2. `dismissed` reset mỗi lần app khởi động (module-level, không lưu localStorage/SQLite) — đúng giả định "chỉ trong phiên hiện tại" của spec.
3. Banner là component mới (`sora-update-banner`) vì không có mẫu prototype sẵn, nhưng tái dùng `sora-button` bên trong — không style nút riêng.
4. Mở link tải bằng `window.open(downloadUrl, '_blank')` — không cần API Wails riêng, webview hỗ trợ sẵn.

## Rủi ro / điểm cần chú ý

- `AppShell.spec.ts` hiện có thể mount mà không mock `CheckForUpdate` — cần mock để tránh gọi binding thật trong test (giống cách `ListConversations` đã được mock).
