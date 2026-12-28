# Wiki note: R-05

- Đã làm: rà soát `HoiDapView.vue` + component liên quan (`AppShell`, `ContextUsageBadge`, `ProcessingSteps`) so với `prototype/Main.dc.html`. Kết luận: không phát hiện sai khác màu/khoảng cách/bố cục đáng kể cần sửa — không có thay đổi code.
- File chính đã xem (không sửa): `app/ui/src/views/HoiDapView.vue`, `app/ui/src/components/AppShell.vue`, `app/ui/src/components/ContextUsageBadge.vue`, `app/ui/src/components/ProcessingSteps.vue`.
- Quyết định/quy tắc mới: không có quy tắc mới; xác nhận lại các quyết định cũ (token màu N-05, tách sidebar R-01/R-02, bổ sung chọn file ngữ cảnh A-05, chỉ số thật A-06) vẫn đúng khi so với prototype.
- Phát hiện kỹ thuật phụ: môi trường cloud không chạy được `xvfb-run wails dev` đầy đủ trong phiên này vì thiếu backend Go/Wails runtime dựng sẵn — dùng `npm run dev` (Vite) + `agent-browser` (qua `npx agent-browser`) để thử chụp ảnh thật, nhưng `HoiDapView` lỗi runtime do gọi thẳng `wailsjs/go/main/App` (không có `window.go` ngoài Wails) — nên trang trắng, chỉ thấy `AppShell`. Nên cân nhắc bổ sung ghi chú này vào `wiki/pages/moi-truong-thi-cong.md` (giới hạn cụ thể hơn: ngay cả Vite dev thuần cũng không render được view gọi IPC thật, không chỉ `wails dev`).
- Ghi nhận dead code không ảnh hưởng hình ảnh: `.sora-hoi-dap__insight-bars`/`.sora-hoi-dap__insight-bar` trong `HoiDapView.vue` không còn dùng trong template — có thể dọn ở lần sau (không thuộc phạm vi R-05).
- Trang wiki nên cập nhật: `wiki/pages/moi-truong-thi-cong.md` (giới hạn test UI bằng Vite thuần), `wiki/pages/prototype-ui.md` (ghi nhận đã đối chiếu Main.dc.html với HoiDapView, không có sai khác).
- Nguồn so sánh dùng: `prototype/Main.dc.html` (file local có thật trong repo, không cần dùng mô tả wiki thay thế).
