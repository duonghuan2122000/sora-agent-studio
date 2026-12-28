# wiki-note R-10

Đã làm: fix layout thuần CSS — khoá chiều cao `AppShell` (`height: 100vh; overflow: hidden`, bỏ `min-height`) và view `HoiDapView` (`height: 100%; overflow: hidden`), thêm `min-height: 0` cho `.sora-hoi-dap__sidebar`/`.sora-hoi-dap__main` để sidebar lịch sử và khung chat (đã sẵn `overflow: auto`) thực sự cuộn riêng thay vì đẩy cuộn toàn trang.

File code chính:
- `app/ui/src/components/AppShell.vue`
- `app/ui/src/views/HoiDapView.vue`
- `app/ui/src/views/HoiDapView.layout.spec.ts` (test mới)

Quyết định/quy tắc mới:
- Không dùng agent-browser/screenshot thật cho fix CSS thuần không đổi DOM — xác nhận bằng test đọc CSS nguồn theo selector (vitest + `?raw` import), nêu rõ giới hạn jsdom không đo layout thật.
- 1 test cũ (`HoiDapView.spec.ts` — toggle insight panel qua link) fail từ trước, không liên quan R-10 (đã xác minh bằng git stash).

Trang wiki nên cập nhật: `wiki/pages/kien-truc-ky-thuat.md` (quy ước layout AppShell/view: luôn khoá height + overflow:hidden ở container cha, để vùng con overflow:auto cuộn riêng).
