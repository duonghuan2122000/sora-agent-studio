# N-05 — SCSS nền

## Việc đã làm
- Thêm `app/ui/src/styles/_variables.scss`: biến màu (`$color-bg`, `$color-surface`, `$color-accent`...), spacing scale 4–24px, font, border-radius; đồng thời export biến CSS runtime (`--bg`, `--surface`, `--accent`...) qua `:root` theo đúng tên biến mô tả trong lộ trình.
- Thêm `app/ui/src/styles/_mixins.scss`: `flex-center`, `surface-card`, `truncate`.
- Thêm `app/ui/src/styles/_reset.scss`: reset tối thiểu (box-sizing, bỏ margin mặc định, list, font kế thừa cho input/button).
- Thêm `app/ui/src/styles/main.scss` làm điểm import chung (`@use variables/mixins/reset`), import vào `app/ui/src/main.ts`.
- Thêm devDependency `sass` (`^1.80.0`, npm resolve lên `1.109.0`) để Vite biên dịch `.scss`.

## Giá trị màu/spacing/font — nguồn trích từ `prototype/*.dc.html`
Quét `grep` màu hex và các giá trị `padding/gap/border-radius/font-size` trong `prototype/Main.dc.html`, `Components.dc.html`, `Settings.dc.html` (không có biến CSS định nghĩa sẵn trong prototype — prototype hard-code giá trị trực tiếp):
- Nền trang: `#F7F6F2` → `$color-bg` / `--bg`.
- Bề mặt card/panel: `#FFFFFF` → `$color-surface` / `--surface`.
- Bề mặt phụ: `#EFEDE7` → `$color-surface-alt`.
- Viền: `#E3E0D9` (nhạt), `#D8D3C8` (đậm hơn).
- Chữ chính: `#211F1C`; chữ phụ: `#716C62`.
- Accent (xanh lá, nút/active): `#2F7D5B`, nền nhạt `#D8E9DE` → `--accent` / `--accent-soft`.
- Trạng thái: danger `#C0392B` (nền nhạt `#F4D9D5`), warning `#B4651A` (nền nhạt `#F7E6D8`), info `#3B6E8F` (nền nhạt `#E8F0F4`).
- Font: `'Inter', system-ui, sans-serif`; cỡ chữ lặp lại nhiều nhất 12.5px/13px/14px/14.5px → map thành `$font-size-sm` (12.5px), `$font-size-base` (14px), `$font-size-md` (14.5px).
- Spacing: các giá trị padding/gap lặp lại 4/6/8/10/12/14/16/20/24px → scale `$space-1`…`$space-9`.
- Border-radius: 6/8/12/14px lặp nhiều nhất, thêm `999px` cho pill (tag/badge) → `$radius-sm/md/lg/xl/pill`.

## Giả định/quyết định tự chọn
- Prototype không khai báo custom property, nên tự đặt tên biến CSS runtime theo đúng gợi ý trong lộ trình (`--bg`, `--surface`, `--accent`) để các hạng mục sau (N-07, làn C) dùng trực tiếp qua `var(--accent)` hoặc SCSS variable tuỳ ngữ cảnh.
- Giữ nguyên `style.css` gốc (do Wails scaffold sinh ra) và import `main.scss` sau đó — tránh đụng tới boilerplate không thuộc phạm vi N-05; `main.scss` không override `html/body` lần hai theo hướng xung đột (reset đặt lại background/color theo palette mới, là chủ đích của N-05).
- Dùng version `sass` do npm tự resolve (`^1.80.0` → cài `1.109.0`) vì không có lockfile ràng buộc version thấp hơn và không có lý do ghim version cũ.

## Kiểm tra
- `npm run build` (gồm `vue-tsc --noEmit` + `vite build`) pass, sinh `app/core/frontend/dist/assets/index-*.css` chứa biến đã biên dịch.
