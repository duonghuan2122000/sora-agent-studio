# Đặc tả tính năng: Khối các bước AI đang xử lý

**Mã PBI**: M-03
**Hạng mục lộ trình**: M-03
**Ngày tạo**: 2026-12-28
**Trạng thái**: Nháp

## Mô tả tổng quan

Khối hiển thị danh sách các bước AI thực hiện khi trả lời một câu hỏi (đọc file, trích xuất, soạn trả lời...), có thể mở/thu gọn, mỗi bước kèm trạng thái done/doing/pending với icon riêng. Dùng mock data, chưa nối luồng thật (sẽ nối ở A-05).

## Kịch bản & luồng người dùng

### Luồng chính
Khi AI xử lý xong một câu hỏi, khối "Đã xử lý qua N bước" hiện phía trên câu trả lời, mặc định thu gọn hoặc mở tuỳ trạng thái; người dùng bấm vào tiêu đề để mở/thu gọn danh sách bước chi tiết.

### Kịch bản chấp nhận
1. Toàn bộ bước đã `done` → tiêu đề hiển thị "Đã xử lý qua N bước" với icon check xanh, danh sách bước đều icon check xanh.
2. Có bước `doing` (đang chạy) → tiêu đề hiển thị "Đang xử lý…" với icon spinner xoay; bước đang chạy icon spinner xoay, bước `pending` icon vòng tròn chấm, bước `done` icon check xanh.
3. Bấm vào tiêu đề → đổi chiều mũi tên (chevron) và ẩn/hiện danh sách bước.

### Trường hợp biên
- Danh sách bước rỗng → không hiển thị khối.
- Nhiều bước `doing` cùng lúc (không nên xảy ra theo nghiệp vụ, nhưng component vẫn render đúng icon theo từng trạng thái, không tự validate).

## Yêu cầu chức năng

- **FR-001**: Component PHẢI nhận một danh sách bước, mỗi bước gồm nhãn (label) và trạng thái (`done` | `doing` | `pending`).
- **FR-002**: Component PHẢI hiển thị icon đúng theo trạng thái: `done` = check xanh, `doing` = spinner xoay, `pending` = vòng tròn chấm (dashed).
- **FR-003**: Component PHẢI có khả năng mở/thu gọn danh sách bước khi bấm vào phần tiêu đề.
- **FR-004**: Tiêu đề khối PHẢI phản ánh đúng trạng thái tổng quát: còn bước `doing` → "Đang xử lý…"; mọi bước đều `done` → "Đã xử lý qua N bước".

## Tiêu chí thành công

- **SC-001**: Component render đúng 3 trạng thái icon (done/doing/pending) khớp 2 biến thể trong prototype (đã xong toàn bộ & đang chạy dở).
- **SC-002**: Người dùng mở/thu gọn được khối bằng một thao tác bấm.

## Giả định

- Props/state truyền vào từ component cha (mock trong giai đoạn này), component không tự gọi API.
- Không cần animation phức tạp ngoài spinner xoay có sẵn (dùng lại kiểu từ `sora-spinner`).

## Ngoài phạm vi

- Nối dữ liệu bước thật từ luồng AI (A-05).
- Lưu trạng thái mở/thu gọn giữa các phiên.
