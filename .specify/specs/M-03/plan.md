# Kế hoạch triển khai: M-03 — Khối các bước AI đang xử lý

**Mã PBI**: M-03

## File thêm/sửa

- `app/ui/src/components/ProcessingSteps.vue` (mới) — component mở/thu gọn
- `app/ui/src/components/ProcessingSteps.spec.ts` (mới) — test render 3 trạng thái + toggle
- `app/ui/src/shared/types.ts` — thêm type `ProcessingStepStatus` ('done'|'doing'|'pending') và `ProcessingStep` { label, status } nếu file đã tồn tại, nếu chưa thì khai local type trong component

## Quyết định kỹ thuật chính

- Đặt ở `src/components/` (không phải `src/components/sora-*`) vì đây là component nghiệp vụ (khối chat), không phải UI control tái dùng chung — theo cùng cách `ContextUsageBadge.vue`, `AppShell.vue` đang đặt.
- Icon dùng inline SVG (check / spinner / dashed circle) giống style trong `prototype/Main.dc.html`, tái dùng animation xoay từ `sora-spinner.scss` (`@keyframes sora-spinner-spin`) cho icon `doing`.
- Trạng thái mở/thu gọn: `ref<boolean>` nội bộ, mặc định mở khi có bước `doing`, mặc định đóng khi tất cả `done` (khớp 2 biến thể prototype: lượt 1 "đóng" theo thiết kế ban đầu mở sẵn do `stepsOpen` mock = true, lượt 4 luôn mở khi đang chạy) — chốt: mặc định mở (`true`) cho cả hai biến thể, người dùng tự đóng nếu muốn, đơn giản và khớp cả 2 ảnh prototype đang mở.
- Tiêu đề tổng: nếu còn bước `doing` → "Đang xử lý…" (icon spinner xoay ở tiêu đề); nếu không còn `doing` → "Đã xử lý qua N bước" (icon check xanh), N = tổng số bước.

## Rủi ro / BR liên quan

- Không có BR cụ thể trong docs/nghiep-vu.md nhắc riêng khối này (chỉ cần khớp dòng lo-trinh.md M-03); rủi ro duy nhất là sai icon/trạng thái — giảm thiểu bằng test render đủ 3 trạng thái.
