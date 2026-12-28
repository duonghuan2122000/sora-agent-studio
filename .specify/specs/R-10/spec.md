# Đặc tả tính năng: Khoá chiều cao AppShell, cuộn riêng sidebar/chat

**Mã PBI**: R-10
**Hạng mục lộ trình**: R-10
**Ngày tạo**: 2026-12-28
**Trạng thái**: Nháp

## Mô tả tổng quan

Khi có nhiều hội thoại (≥10) hoặc một hội thoại nhiều tin nhắn, sidebar lịch sử (`HoiDapView.vue`) và khung chat hiện không bị giới hạn chiều cao thật sự (`AppShell`/`HoiDapView` dùng `min-height`, không có `overflow: hidden`), nên toàn trang bị đẩy cuộn dọc, khiến nav AppShell (Hỏi đáp/Cài đặt) trôi khỏi màn hình.

## Kịch bản & luồng người dùng

### Luồng chính
Given người dùng có ≥10 hội thoại trong lịch sử hoặc một hội thoại nhiều tin nhắn,
When mở trang Hỏi đáp,
Then trang không cuộn dọc toàn trang; sidebar lịch sử và khung chat tự cuộn riêng bên trong vùng cố định; nav AppShell luôn hiện cố định trong khung nhìn.

### Trường hợp biên
- Danh sách file phiên dài cũng không đẩy layout.
- Màn hình thấp (viewport height nhỏ) vẫn không sinh scroll toàn trang.

## Yêu cầu chức năng

- **FR-001**: `AppShell` PHẢI khoá chiều cao theo viewport (không cho phép nội dung con đẩy cao hơn) và không sinh scrollbar toàn trang.
- **FR-002**: Sidebar lịch sử hội thoại và khung chat trong `HoiDapView` PHẢI tự cuộn riêng (overflow nội bộ) khi nội dung vượt quá vùng hiển thị của chúng.
- **FR-003**: Nav AppShell (Hỏi đáp/Cài đặt) PHẢI luôn nằm trong khung nhìn, không bị đẩy ra ngoài bất kể số lượng hội thoại/tin nhắn.

## Tiêu chí thành công

- **SC-001**: Với ≥10 hội thoại giả lập, `document.scrollingElement.scrollHeight` bằng chiều cao viewport (không có cuộn trang).
- **SC-002**: Vùng `.sora-hoi-dap__history` và `.sora-hoi-dap__chat` có `overflow: auto`/`scroll` áp dụng và tự cuộn khi nội dung dài.

## Giả định

- Không cần gọi LLM thật; chỉ cần dữ liệu hội thoại/tin nhắn giả lập để kiểm tra layout.
- Giữ nguyên cấu trúc DOM/class hiện có, chỉ sửa CSS (height/overflow).

## Ngoài phạm vi

- Không đổi nghiệp vụ hội thoại, không đổi IPC/API.
