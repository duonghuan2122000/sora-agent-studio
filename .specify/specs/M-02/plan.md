# Plan — M-02 (chế độ gọn)

File thêm/sửa:
- `app/ui/src/components/ContextUsageBadge.vue` (mới) — props `used`, `total`; dùng lại `sora-progress`.
- `app/ui/src/components/ContextUsageBadge.spec.ts` (mới) — test % hiển thị.
- `app/ui/src/views/HoiDapView.vue` (sửa) — thêm badge vào `__header`, cạnh model select; thêm mock `used`/`total`.

Quyết định kỹ thuật:
- Không tạo component `sora-*` mới (badge không phải control dùng chung, đặt thẳng ở `components/`, không prefix `sora-`), chỉ compose lại `sora-progress` đã có sẵn (làn C-07).
- % = `Math.min(100, Math.round((used / total) * 100))`, `total <= 0` → 0% để tránh NaN/chia 0.
- Nhãn hiển thị "x/y token" dùng `toLocaleString()` cho dễ đọc số lớn.

Rủi ro/BR liên quan: không có BR nghiệp vụ riêng (đây là UI khung, chưa nối BE) — chỉ cần khớp tiêu chí xong của dòng M-02 trong lo-trinh.md.
