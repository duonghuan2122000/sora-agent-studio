# C-01 — sora-button

- Component: `app/ui/src/components/sora-button/` (`sora-button.vue` + `sora-button.scss` + `sora-button.spec.ts`).
- Props: `variant` (`primary|secondary|ghost|danger`, default `primary`), `disabled` (boolean), `iconOnly` (boolean). Slot mặc định cho label, slot `icon` cho icon.
- Icon-only: ẩn label, chỉ hiển thị icon, kích thước vuông 38px (theo `prototype/Components.dc.html`).
- Dùng biến SCSS có sẵn từ N-05 (`$color-accent`, `$color-danger`, `$space-*`, `$radius-md`, `$font-family-base`...), không định nghĩa lại.
- Test Vitest: render đúng class theo từng variant, trạng thái disabled, và icon-only ẩn label.
- Quyết định tự chọn: bỏ variant "icon-only" riêng khỏi enum `variant` (theo lộ trình liệt kê 4 variant: primary/secondary/ghost/danger), xử lý icon-only như một flag độc lập (`iconOnly`) kết hợp được với mọi variant — khớp cách prototype dùng icon button riêng biệt với border giống secondary.
