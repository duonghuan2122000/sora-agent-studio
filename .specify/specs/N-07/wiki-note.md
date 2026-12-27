# N-07 — Khung layout app (AppShell.vue)

- `app/ui/src/components/AppShell.vue`: sidebar tĩnh (logo "Sora Agent" + nav "Hỏi đáp"/"Cài đặt", highlight item đang active bằng `.router-link-active`, không gạch chân) + vùng `<main>` chứa `<router-view>`.
- `app/ui/src/router/index.ts`: `vue-router` 4 (hash history) với 2 route `/hoi-dap` (`HoiDapView.vue`) và `/cai-dat` (`CaiDatView.vue`), cả hai view đang rỗng (chỉ 1 div placeholder, chưa có nội dung — để làn M làm ở M-01+).
- `app/ui/src/App.vue` và `main.ts` gắn router, render `AppShell`.
- Dùng biến SCSS có sẵn từ N-05 (`$color-*`, `$space-*`, `$radius-*`, `$font-*`) qua `@use '../styles/variables' as v`, không định nghĩa lại.
- Bố cục sidebar lấy từ `prototype/Main.dc.html` phần `<aside>` ngoài cùng (logo, nav), không copy phần "Phiên hỏi đáp mới"/"File trong phiên này"/lịch sử — các phần đó thuộc nội dung view Hỏi đáp (M-01), ngoài phạm vi N-07.
- Test: `app/ui/src/components/AppShell.spec.ts` — render 2 nav item, chuyển route `/hoi-dap` ↔ `/cai-dat` đổi view hiển thị.
- Đã thêm dependency `vue-router@^4`.
- Xoá `HelloWorld.vue` (scaffold mặc định Wails, không còn dùng).
