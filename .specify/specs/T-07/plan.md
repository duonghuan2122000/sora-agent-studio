# Kế hoạch: T-07 — Tuỳ chọn bật/tắt thông báo khi có câu trả lời mới

## File thêm/sửa

- `app/core/app.go`: `notifyIfHidden` kiểm thêm `a.settings.Get("notifications_enabled")` — nếu giá trị `"false"` thì bỏ qua, không gọi `replyNotifier` (FR-002/FR-003, mặc định bật khi chưa cấu hình vì `Get` trả `""` ≠ `"false"`).
- `app/core/app_test.go`: thêm test cho nhánh tắt tuỳ chọn.
- `app/ui/src/composables/useNotificationSettings.ts` (mới): `enabled`, `refresh()`, `setEnabled(value)` qua `GetSetting`/`SaveSetting` key `notifications_enabled` (giống pattern `usePromptSettings`, S-06) — tự lưu ngay khi `setEnabled` được gọi (không cần nút Lưu riêng).
- `app/ui/src/views/CaiDatView.vue`: thêm 1 checkbox "Thông báo khi có câu trả lời mới" trong tab Prompt & Instruction (không có tab riêng nào khác phù hợp hơn, không tạo tab mới cho 1 tuỳ chọn).
- `app/ui/src/views/CaiDatView.spec.ts` + `useNotificationSettings.spec.ts` (mới): test đọc/lưu.

## Quyết định kỹ thuật

- Không tạo BE method/IPC mới — dùng thẳng `GetSetting`/`SaveSetting` đã có (generic key/value, cùng cơ chế `S-06`).
- Không tạo `sora-toggle` component mới (chưa có pattern toggle thật nào trong `app/ui/src/components/`, prototype `.dc.html` cũng không có mẫu cụ thể) — dùng checkbox gốc `<input type="checkbox">` với class `sora-cai-dat__toggle`, đủ cho 1 tuỳ chọn bật/tắt đơn giản.
- Key lưu: `notifications_enabled`, giá trị `"true"`/`"false"` (string, giống convention các setting khác). Thiếu/rỗng = bật (FR-003).

## Rủi ro

- Không có.
