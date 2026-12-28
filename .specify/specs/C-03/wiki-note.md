# C-03 — sora-tag

Thi công ở chế độ `--batch` (không sửa `docs/lo-trinh.md`/`wiki/`, chỉ ghi note này để gộp sau).

## Kết quả

- Thêm `app/ui/src/components/sora-tag/sora-tag.vue` + `.scss` + `.spec.ts`.
- Component `sora-tag`: prop `tone` (`default | success | warning | danger | neutral`, mặc định `default`), class `sora-tag--<tone>`, dùng biến SCSS từ `app/ui/src/styles/_variables.scss` (`$color-accent-soft` cho success, `$color-warning-soft`/`$color-danger-soft` cho warning/danger, `$color-surface-alt`/`$color-surface` cho default/neutral).
- Test Vitest: render đúng class theo từng tone + mặc định `default`. `vitest run`, `eslint .`, `vue-tsc --noEmit` đều pass (toàn bộ 5 file test, 17 test).

## Quyết định tự chọn

- Không có bước nào dừng để hỏi làm rõ; theo đúng mẫu đã có của `sora-button`/`sora-tabs` (file riêng theo component, `@use`/`@import` SCSS theo biến chung, test `it.each` theo tone).
- Đặt tên tone tiếng Anh (`default/success/warning/danger/neutral`) khớp mô tả tiếng Việt trong `lo-trinh.md` (mặc định/thành công/cảnh báo/lỗi/trung tính) và khớp quy ước đặt tên prop của các component `sora-*` khác.

## Việc còn lại khi gộp (không làm trong batch này)

- Đánh dấu `✅ C-03` và tick checkbox tương ứng trong `docs/lo-trinh.md`.
- Chạy skill `sora-wiki` để cập nhật `wiki/pages/component-library.md` (bỏ C-03 khỏi danh sách "chưa làm").
