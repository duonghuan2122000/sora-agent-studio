# Wiki note: M-04

Đã làm: panel "Chỉ số nổi bật" ẩn/hiện trong `HoiDapView.vue` — toggle qua nút ở header và qua link "Xem chỉ số nổi bật →" trong bong bóng trả lời của AI. Mặc định ẩn. State quản lý bằng composable `ref` cục bộ của view (không dùng Pinia — project chưa có dependency này, thêm chỉ để toggle 1 boolean là dư thừa).

File code chính:
- `app/ui/src/composables/useInsightPanel.ts` (mới) — `{ visible, toggle, show, hide }`.
- `app/ui/src/views/HoiDapView.vue` (sửa) — nút toggle header `.sora-hoi-dap__insight-toggle`, panel `<aside class="sora-hoi-dap__insight">` (mock số liệu/biểu đồ/nguồn dữ liệu theo `prototype/Main.dc.html`), link `.sora-hoi-dap__insight-link` trong message id=2.
- `app/ui/src/views/HoiDapView.spec.ts` (sửa) — 2 test mới: toggle qua header, hiện qua link trong câu trả lời.

Quyết định/quy tắc mới:
- Quy ước: khi lộ trình ghi "Pinia/composable", ưu tiên composable `ref` cục bộ nếu Pinia chưa là dependency của `app/ui` và nhu cầu state chỉ là 1-2 biến đơn giản trong 1 view — tránh thêm dependency không cần thiết.
- Nút "Phân tích lại" trong panel chỉ render UI tĩnh, chưa gắn handler — A-06 sẽ nối logic gọi lại LLM.

Trang wiki nên cập nhật: `wiki/pages/kien-truc-ky-thuat.md` (ghi nhận quy ước composable vs Pinia ở trên) và có thể `wiki/pages/prototype-ui.md` nếu cần nhắc panel insight đã lên code thật.
