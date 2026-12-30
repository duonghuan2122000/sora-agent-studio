# Đặc tả tính năng: Theo dõi trạng thái ẩn/hiện cửa sổ để thông báo

**Mã PBI**: T-04
**Hạng mục lộ trình**: T-04
**Ngày tạo**: 2026-12-30
**Trạng thái**: Nháp

## Mô tả tổng quan

Ứng dụng cần biết cửa sổ đang ẩn hay hiện, và khi một câu trả lời hoàn tất lúc cửa sổ đang ẩn, phát một tín hiệu nội bộ kèm thông tin tối thiểu (hội thoại nào, đoạn preview ngắn) để bước kế tiếp (gửi thông báo hệ điều hành, `T-05`) sử dụng. Không gửi tín hiệu khi người dùng đang nhìn thấy cửa sổ — tránh làm phiền không cần thiết.

## Kịch bản & luồng người dùng

### Luồng chính

Given cửa sổ ứng dụng đang ẩn (người dùng đã thu nhỏ xuống khay),
When một câu hỏi được gửi và nhận đủ câu trả lời (không phải đang trả lời dở),
Then hệ thống phát đúng 1 tín hiệu nội bộ kèm hội thoại đó và một đoạn preview ngắn của câu trả lời.

### Kịch bản chấp nhận

1. Cửa sổ đang ẩn, gửi câu hỏi và nhận câu trả lời hoàn tất → tín hiệu nội bộ được phát đúng 1 lần, kèm đúng hội thoại và đoạn preview rút gọn từ nội dung trả lời.
2. Cửa sổ đang hiện, gửi câu hỏi và nhận câu trả lời hoàn tất → không có tín hiệu nào được phát.
3. Câu trả lời dài → đoạn preview bị cắt ngắn, không lộ toàn bộ nội dung.

### Trường hợp biên

- Câu trả lời rỗng hoặc rất ngắn → vẫn phát tín hiệu bình thường (preview là chính nội dung đó, không cắt gì thêm).
- Chưa từng có thao tác ẩn/hiện nào (trạng thái mặc định lúc khởi động) → coi là đang hiện, không phát tín hiệu.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI theo dõi được trạng thái cửa sổ đang ẩn hay đang hiện tại mọi thời điểm.
- **FR-002**: Hệ thống PHẢI phát đúng 1 tín hiệu nội bộ (kèm hội thoại liên quan và đoạn preview rút gọn của câu trả lời) khi một câu trả lời hoàn tất hẳn trong lúc cửa sổ đang ẩn.
- **FR-003**: Hệ thống KHÔNG ĐƯỢC phát tín hiệu khi câu trả lời hoàn tất lúc cửa sổ đang hiện.
- **FR-004**: Đoạn preview trong tín hiệu PHẢI được cắt ngắn, không chứa toàn bộ nội dung câu trả lời khi nội dung đó dài.

## Tiêu chí thành công

- **SC-001**: 100% câu trả lời hoàn tất lúc cửa sổ ẩn phát đúng 1 tín hiệu nội bộ kèm đúng hội thoại.
- **SC-002**: 100% câu trả lời hoàn tất lúc cửa sổ hiện không phát tín hiệu nào (không có thông báo thừa khi người dùng đang nhìn thấy câu trả lời).

## Giả định

- Mặc định khi khởi động, cửa sổ coi là đang hiện (chưa ẩn) cho tới khi có thao tác ẩn cửa sổ đầu tiên — khớp hành vi thực tế (app mở cửa sổ ngay khi khởi động).
- "Tín hiệu nội bộ" ở đây là cơ chế nội bộ trong tiến trình BE (không phải sự kiện gửi qua IPC cho giao diện) — vì bước tiêu thụ tín hiệu (`T-05`, gửi OS notification) hoàn toàn ở phía BE, không cần FE biết.
- Độ dài preview rút gọn: đủ ngắn để không làm lộ nội dung nhạy cảm trong một dòng thông báo hệ điều hành (ước lượng ~120 ký tự), không cần cấu hình được ở hạng mục này.

## Ngoài phạm vi

- Gửi OS notification thật (thư viện, nội dung hiển thị, click-to-focus) — đó là `T-05`.
- Tuỳ chọn bật/tắt thông báo trong Cài đặt — đó là `T-07`.
- Thay đổi hành vi menu tray hay override đóng cửa sổ — đã xong ở `T-01`/`T-02`/`T-03`.
