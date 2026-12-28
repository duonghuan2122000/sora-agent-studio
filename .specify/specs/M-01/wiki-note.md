# M-01 — ghi chú để gắn vào wiki sau

- File chính: `app/ui/src/views/HoiDapView.vue` (+ test `HoiDapView.spec.ts`).
- Dựng khung tĩnh theo `prototype/Main.dc.html`: sidebar (nút "Phiên hỏi đáp mới", "File trong phiên này", "Lịch sử hội thoại", user), main column (header với tiêu đề + `sora-select` chọn model, khung chat gồm các `sora-chat-bubble`, input bar với `sora-textarea` + 2 `sora-button` icon-only đính kèm/gửi). Dữ liệu mock cứng khai báo trong `<script setup>` của component.
- Không dựng phần context-usage badge, nút toggle "Chỉ số nổi bật", khối "các bước AI đang xử lý", panel bên phải, overlay kéo-thả — các phần này thuộc M-02…M-06.
- Quyết định tự chọn: sidebar của view **không lặp lại khối điều hướng** (nav Hỏi đáp/Cài đặt) vì `AppShell.vue` (làn N) đã có sidebar + nav riêng bọc ngoài mọi view; lặp lại sẽ tạo 2 nav chồng nhau không đúng với kiến trúc N-07 hiện có. Sidebar của `HoiDapView` chỉ còn các phần đặc thù của phiên hỏi đáp (nút phiên mới, file trong phiên, lịch sử hội thoại, user) — đúng tinh thần mô tả M-01 trừ phần "nav" đã có sẵn ở tầng AppShell.
- Chỉ dùng lại component `sora-*` có sẵn của làn C: `sora-button`, `sora-select`, `sora-textarea`, `sora-chat-bubble`, `sora-file-chip`, `sora-avatar` — không tạo bản sao.
- Đã chạy: `eslint .`, `vue-tsc --noEmit`, `vitest run` (toàn bộ 16 file test, 45 test, pass).
