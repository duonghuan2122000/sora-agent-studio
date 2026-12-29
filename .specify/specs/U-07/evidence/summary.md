# Bằng chứng: U-07 — Banner thông báo cập nhật (FE)

## File thêm/sửa

- `app/ui/src/composables/useAppUpdate.ts` — singleton `updateInfo`/`dismissed`, `checkForUpdate()` (gọi binding `CheckForUpdate`, nuốt lỗi), `dismiss()`, `Events.On(UPDATE_AVAILABLE)`, `resetAppUpdate()`.
- `app/ui/src/components/sora-update-banner/{sora-update-banner.vue,.scss}` — props `version`/`downloadUrl`, emit `close`, dùng lại `sora-button` cho 2 hành động.
- `app/ui/src/components/AppShell.vue` — gọi `useAppUpdate()`, `checkForUpdate()` trong `onMounted`, render banner ở `<main>` khi `updateInfo && !dismissed`.
- `app/ui/src/components/AppShell.spec.ts` — mock thêm `CheckForUpdate`, `resetAppUpdate()` trong `beforeEach`.

## T002/T004 — `vitest run` (file mới)

```
Test Files  2 passed (2)
Tests       7 passed (7)
```

- `useAppUpdate.spec.ts`: có bản mới (`checkForUpdate` set `updateInfo`), không có bản mới (giữ `null`), lỗi mạng (không throw, giữ `null`), `dismiss()` giữ nguyên sau khi check lại, event `UPDATE_AVAILABLE` set `updateInfo`.
- `sora-update-banner.spec.ts`: render đúng version, emit `close` khi bấm nút đóng.

**SC-001/SC-002 đạt**.

## T007 — toàn bộ `app/ui`

```
vue-tsc --noEmit  → không lỗi
eslint .          → 0 lỗi (1 warning pre-existing không liên quan: vue/no-v-html)
vitest run        → 134/134 pass (28 test file, tăng từ 127/127 trước U-07, không phá test cũ)
```

**SC-003 đạt**.

## FR → kết quả

- FR-001 (tự gọi kiểm tra khi mở app): `AppShell.vue` `onMounted` gọi `checkForUpdate()`.
- FR-002 (banner ở cấp khung ứng dụng, đúng version + link): `sora-update-banner` render trong `AppShell.vue`'s `<main>` — thấy ở mọi view con.
- FR-003 (không banner/không crash khi không có bản mới hoặc lỗi): `checkForUpdate()` try/catch nuốt lỗi, `updateInfo` giữ `null` → `v-if` không render.
- FR-004 (đóng không hiện lại trong phiên): `dismissed` ref, test `dismiss() hides the banner even if checked again` xác nhận.
- FR-005 (tái dùng `sora-*`): `sora-update-banner` dùng `sora-button` cho cả 2 nút, không style nút riêng.
