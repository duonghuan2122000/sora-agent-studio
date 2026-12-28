# Kế hoạch triển khai: R-10

File sửa:
- `app/ui/src/components/AppShell.vue`: `.sora-app-shell` đổi `min-height: 100vh` → `height: 100vh; overflow: hidden;`; `&__content` thêm `overflow: hidden; display: flex; flex-direction: column;`.
- `app/ui/src/views/HoiDapView.vue`: `.sora-view--hoi-dap` đổi `min-height: 100%` → `height: 100%; overflow: hidden;`; `.sora-hoi-dap__sidebar` thêm `min-height: 0;`; `.sora-hoi-dap__main` thêm `min-height: 0;`.
- Test mới: `app/ui/src/views/HoiDapView.layout.spec.ts` (kiểm tra class/CSS cấu trúc overflow, không cần browser thật).

Quyết định kỹ thuật:
- Thuần CSS, không đổi DOM/props/IPC. `.sora-hoi-dap__history` và `.sora-hoi-dap__chat` đã có `overflow: auto; flex: 1;` sẵn — chỉ cần khoá chiều cao của container cha (AppShell → content → view) để các vùng con này thực sự bị giới hạn thay vì bị đẩy cao theo nội dung.
- Không dùng `agent-browser`/screenshot thật (môi trường cloud không có GUI thật; xem `wiki/pages/moi-truong-thi-cong.md`) — xác nhận fix bằng unit test kiểm tra computed style/class qua vitest + jsdom là đủ cho thay đổi CSS thuần, không có giao diện mới.

Rủi ro: jsdom không tính layout thật (scrollHeight luôn 0) nên SC-001 không đo được bằng vitest; thay vào đó test kiểm tra đúng class CSS (`height`/`overflow`) được áp dụng đúng selector qua đọc style nguồn (static check) — ghi rõ giới hạn trong evidence.
