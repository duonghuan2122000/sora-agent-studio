# Wiki note: M-03 — Khối các bước AI đang xử lý

- Đã làm: Component `ProcessingSteps.vue` (FE) hiển thị danh sách bước AI xử lý, mở/thu gọn khi bấm tiêu đề, icon theo trạng thái done/doing/pending; test 5 case đều pass, lint/typecheck sạch.
- File code chính:
  - `app/ui/src/components/ProcessingSteps.vue`
  - `app/ui/src/components/ProcessingSteps.scss`
  - `app/ui/src/components/ProcessingSteps.spec.ts`
- Quyết định/quy tắc mới:
  - Component đặt thẳng trong `src/components/` (không phải `src/components/sora-*`) vì là component nghiệp vụ của khối chat, không phải UI control tái dùng — giống cách `AppShell.vue`, `ContextUsageBadge.vue` đang đặt.
  - Props: `steps: { label: string; status: 'done'|'doing'|'pending' }[]`. Không có type dùng chung ở `shared/types.ts` (file này chưa tồn tại) — export `ProcessingStep`/`ProcessingStepStatus` ngay trong component, nối A-05 sẽ cân nhắc chuyển ra `shared/types.ts` nếu cần dùng chung với core.
  - Mặc định mở (`open = true`) cho mọi trường hợp (khớp cả 2 biến thể trong `prototype/Main.dc.html`), người dùng tự đóng nếu muốn.
  - Tiêu đề: còn bước `doing` → "Đang xử lý…" (icon spinner xoay); hết `doing` → "Đã xử lý qua N bước" (icon check xanh).
- Trang wiki nên cập nhật: `wiki/pages/kien-truc-ky-thuat.md` (quy ước component business vs sora-* UI control), `wiki/pages/lo-trinh-va-lan.md` (M-03 chuyển sang hoàn thành, chờ `/sora-new-features` tổng hợp).
