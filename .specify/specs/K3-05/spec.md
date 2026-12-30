# Đặc tả tính năng: Xác nhận FE hiện banner lỗi rõ ràng khi crawl URL lỗi

**Mã PBI**: K3-05
**Hạng mục lộ trình**: K3-05
**Ngày tạo**: 2026-12-30
**Trạng thái**: Nháp

## Mô tả tổng quan

Theo khuyến nghị để lại ở `K3-03`: trước khi viết UI mới cho banner lỗi crawl, cần xác nhận lại xem FE đã đáp ứng yêu cầu này từ trước hay chưa (rất giống tình huống `K3-01`/`K3-03` — giả thuyết lỗi hoá ra đã được xử lý đúng ở hạng mục trước, chỉ thiếu coverage xác nhận). Đọc `HoiDapView.vue`/`useChat.ts` cho thấy: khi `SendMessage` trả lỗi (bao gồm lỗi crawl từ `K-05`/`K3-03`), composable xoá placeholder bong bóng trả lời đang chờ (không hiện bong bóng "đang xử lý bình thường"), set `error`/`errorKind`, và view render `<sora-chat-error-card>` tách biệt với danh sách `messages` — đúng tiêu chí xong của `K3-05`. Hạng mục này xác nhận lại bằng test thay vì viết UI mới.

## Kịch bản & luồng người dùng

### Luồng chính

1. Người dùng hỏi kèm 1 URL, crawl lỗi (timeout/HTTP lỗi/SSRF-block/nội dung quá ngắn).
2. `SendMessage` trả lỗi (đã đúng từ `K-05`/`K3-03`, không đụng BE ở hạng mục này).
3. FE hiện banner lỗi rõ ràng (`sora-chat-error-card`) ngay dưới khung chat, không thêm bong bóng trả lời giả như câu hỏi thành công; người dùng có thể bấm thử lại.

### Kịch bản chấp nhận

1. **Given** `send()` được gọi và `SendMessage` (mock) reject với lỗi crawl thật (vd `"lấy nội dung trang \"https://...\" thất bại: ..."`), **When** lỗi xảy ra, **Then** `messages` không có bong bóng trả lời cho câu hỏi này (placeholder bị xoá), `error`/`errorKind` được set đúng để `sora-chat-error-card` hiện ra.
2. **Given** lỗi crawl là lỗi mạng (khớp `NETWORK_ERROR_RE`), **When** hiện banner, **Then** `errorKind === 'network'`. **Given** lỗi crawl không khớp pattern mạng (vd lỗi nội dung quá ngắn `K-08`, SSRF-block), **When** hiện banner, **Then** `errorKind === 'unknown'` nhưng `message` vẫn là lý do thật (không phải message mặc định chung chung) — đã xác nhận ở `K3-03`.
3. **Given** banner lỗi đang hiện, **When** người dùng bấm "Thử lại", **Then** gửi lại đúng câu hỏi/fileID vừa thất bại (hành vi `retry()` đã có, không đổi).

### Trường hợp biên

- Nhiều lần gửi lỗi liên tiếp (gửi lại vẫn lỗi) — banner cập nhật đúng lỗi mới nhất, không chồng nhiều banner cũ.
- Lỗi xảy ra khi KHÔNG có URL (lỗi bình thường khác, không phải crawl) — banner vẫn hiện đúng như cơ chế chung, không phân biệt nguồn lỗi (đã đúng từ `X-02`).

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI xác nhận (bằng test, không chỉ đọc code) rằng khi `SendMessage` trả lỗi crawl, không có bong bóng trả lời giả xuất hiện trong danh sách tin nhắn.
- **FR-002**: Hệ thống PHẢI xác nhận rằng `errorKind`/`error` được set đúng để `sora-chat-error-card` render với đúng nội dung lỗi crawl thật (không phải message mặc định).
- **FR-003**: Nếu khi viết test phát hiện có khoảng hở thật (hành vi sai khác với mô tả trên) → sửa code tương ứng, không chỉ dừng ở xác nhận.

## Tiêu chí thành công

- **SC-001**: Test mới (hoặc test đã đủ, chỉ cần xác nhận lại) chứng minh đúng luồng mô tả ở kịch bản chính, `vitest run` pass.
- **SC-002**: Không hồi quy — toàn bộ test hiện có của `useChat.spec.ts` vẫn pass.

## Giả định

- Không cần build UI mới cho banner — component `sora-chat-error-card` đã tồn tại và đã dùng đúng cách (xác nhận ở trên); nếu quá trình viết test phát hiện sai khác, sẽ sửa, không phải thiết kế lại từ đầu.
- Không đụng BE (`K-05`/`K3-03` đã xử lý đúng phần trả lỗi).

## Ngoài phạm vi

- Thiết kế lại giao diện/animation banner lỗi.
- Các hạng mục khác ngoài lane `K3`.
