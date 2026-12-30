# Kế hoạch triển khai: G-03

## File sẽ sửa

- `app/ui/src/views/CaiDatView.vue` — thêm `min-height: 0; overflow-y: auto;` vào `.sora-view--cai-dat` để vùng nội dung cuộn riêng trong khung cha `overflow: hidden` của `AppShell.vue` (R-10 pattern).
- `app/ui/src/views/CaiDatView.spec.ts` (test mới, nếu chưa có) hoặc thêm test layout tương tự `HoiDapView.layout.spec.ts` — xác nhận CSS có `min-height: 0`/`overflow` đúng quy ước.

## Quyết định kỹ thuật

- Không đổi `.sora-app-shell__content` (đã đúng `overflow: hidden`) — chỉ sửa phía `CaiDatView.vue`, đúng quy ước file riêng cho làn `G`.
- Giữ nguyên bố cục 1 cột, `max-width: 900px`, padding `36px 44px` — đã khớp prototype, không đổi.
- Không đổi khối "Kết nối đã lưu" (đã đúng dạng card viền nhấn theo prototype).

## Rủi ro / lưu ý

- Việc thêm `overflow-y: auto` có thể làm xuất hiện thanh cuộn ở khung nội dung Cài đặt khi không cần thiết trên màn hình cao — chấp nhận được, đây là hành vi chuẩn khi nội dung vừa đủ (không tràn thì không có thanh cuộn).
- Test xác nhận bằng cách đọc CSS nguồn (regex như `HoiDapView.layout.spec.ts`) thay vì đo kích thước DOM thật trong jsdom (jsdom không tính layout thật).
