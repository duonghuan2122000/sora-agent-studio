# Danh sách task: U-07

- [x] T001 Tạo `app/ui/src/composables/useAppUpdate.ts`: singleton `updateInfo`/`dismissed`, `checkForUpdate()`, `dismiss()`, `Events.On(UPDATE_AVAILABLE)`, `resetAppUpdate()` cho test
- [x] T002 Tạo `app/ui/src/composables/useAppUpdate.spec.ts`: test có cập nhật/không có/lỗi + dismiss không hiện lại
- [x] T003 Tạo `app/ui/src/components/sora-update-banner/{sora-update-banner.vue,sora-update-banner.scss}`: props version/downloadUrl, emit close, dùng `sora-button`
- [x] T004 Tạo `app/ui/src/components/sora-update-banner/sora-update-banner.spec.ts`: render đúng props, emit close
- [x] T005 Sửa `app/ui/src/components/AppShell.vue`: gọi `useAppUpdate()` trong `onMounted`, render banner khi có `updateInfo` và chưa dismiss
- [x] T006 Sửa `app/ui/src/components/AppShell.spec.ts` nếu cần mock `CheckForUpdate` để không vỡ test
- [x] T007 Chạy `vue-tsc --noEmit` + `eslint .` + `vitest run` trong `app/ui`
- [x] T008 Ghi bằng chứng vào `.specify/specs/U-07/evidence/summary.md`
