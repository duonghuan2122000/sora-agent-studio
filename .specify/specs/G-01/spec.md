# Đặc tả tính năng: Gộp cột "File trong phiên này" vào sidebar chung

**Mã PBI**: G-01
**Hạng mục lộ trình**: G-01
**Ngày tạo**: 2026-12-30
**Trạng thái**: Nháp

## Mô tả tổng quan

Màn Hỏi đáp hiện có 3 cột: sidebar chung (nav + Lịch sử hội thoại, ở `AppShell`), cột riêng "File trong phiên này", và khung chat — lệch so với prototype gốc chỉ có 2 cột (1 sidebar chung + khung chat). Tính năng này gộp danh sách "File trong phiên này" vào đúng 1 cột sidebar chung duy nhất, bỏ hẳn cột riêng, để màn Hỏi đáp khớp lại bố cục 2 cột như prototype.

## Kịch bản & luồng người dùng

### Luồng chính

Given người dùng đang ở màn Hỏi đáp và đã tải lên một hoặc nhiều file trong phiên hiện tại,
When họ nhìn vào bố cục màn hình,
Then họ chỉ thấy 1 cột sidebar bên trái (chứa nav, danh sách file của phiên, và Lịch sử hội thoại) và khung chat bên phải — không còn cột thứ 3 riêng cho file.

### Kịch bản chấp nhận

1. Mở màn Hỏi đáp, chưa tải file nào → sidebar chung hiển thị bình thường (nav + Lịch sử hội thoại), không có khối "File trong phiên này" trống chiếm chỗ.
2. Tải lên 1 file trong phiên chat → file đó xuất hiện trong khối "File trong phiên này" nằm trong sidebar chung, không phải cột riêng.
3. Tải lên nhiều file, trạng thái xử lý khác nhau (đang xử lý/xong) → tất cả hiển thị đúng trạng thái như trước, chỉ khác vị trí (trong sidebar chung).
4. So khớp bằng mắt với `prototype/Main.dc.html` → màn Hỏi đáp chỉ còn 2 cột.

### Trường hợp biên

- Phiên chat có nhiều file (sidebar chung dài ra do cả nav + file + lịch sử) → khối file có cuộn riêng hoặc toàn bộ sidebar cuộn được, không vỡ layout hay che khuất Lịch sử hội thoại.
- Chuyển sang màn Cài đặt rồi quay lại Hỏi đáp → danh sách file của phiên vẫn hiển thị đúng như trước khi chuyển.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI bỏ cột `<aside>` riêng "File trong phiên này" hiện có trong khung Hỏi đáp.
- **FR-002**: Hệ thống PHẢI hiển thị danh sách file của phiên chat hiện tại (tên, phần mở rộng, trạng thái) bên trong cùng 1 cột sidebar chung đang hiển thị nav và Lịch sử hội thoại.
- **FR-003**: Hệ thống PHẢI giữ nguyên dữ liệu và trạng thái hiển thị của từng file (tên, ext, status) như trước khi gộp — không mất thông tin.
- **FR-004**: Khối "File trong phiên này" trong sidebar chung CHỈ hiển thị khi đang ở màn Hỏi đáp (không hiện ở màn Cài đặt), nhất quán với cách Lịch sử hội thoại được hiển thị có điều kiện theo route.
- **FR-005**: Hệ thống PHẢI giữ nguyên toàn bộ logic chat, IPC và panel xem nội dung file bên phải (không thuộc phạm vi thay đổi).

## Tiêu chí thành công

- **SC-001**: Màn Hỏi đáp chỉ còn đúng 2 cột (sidebar chung + khung chat) khi so khớp bằng mắt với `prototype/Main.dc.html`.
- **SC-002**: Danh sách file trong phiên hiện đúng, đầy đủ, không có lỗi hiển thị trong sidebar chung.
- **SC-003**: Không có hồi quy ở chức năng chat/upload file/xem nội dung file đã có trước đó.
- **SC-004**: Bộ test tự động (`vitest run`) qua, có cập nhật test layout phản ánh đúng bố cục 2 cột.

## Giả định

- Khối "File trong phiên này" được đặt trong sidebar chung của `AppShell.vue`, vị trí dưới "Lịch sử hội thoại" theo đúng gợi ý trong `docs/lo-trinh-v2.md`.
- Việc ẩn/hiện khối file theo route tái dùng đúng cơ chế mà `G-02` sẽ áp dụng cho "Lịch sử hội thoại" (ẩn khi không ở `/hoi-dap`); hai hạng mục không xung đột vì mỗi hạng mục chỉnh đúng khối của mình.
- Component `sora-file-chip` dùng lại nguyên trạng, không đổi API.

## Ngoài phạm vi

- Không sửa logic `useConversationHistory` hay cách Lịch sử hội thoại hoạt động (thuộc `G-02`).
- Không sửa layout màn Cài đặt (thuộc `G-03`).
- Không thay đổi logic chat, IPC, hoặc panel xem nội dung file bên phải (`sora-hoi-dap__insight`).
