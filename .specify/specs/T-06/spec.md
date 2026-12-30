# Đặc tả tính năng: FE tự focus đúng hội thoại khi click OS notification

**Mã PBI**: T-06
**Hạng mục lộ trình**: T-06
**Ngày tạo**: 2026-12-30
**Trạng thái**: Nháp

## Mô tả tổng quan

Khi FE nhận tín hiệu `FOCUS_CONVERSATION` (hợp đồng đã chốt ở `T-05`), ứng dụng tự động mở đúng hội thoại liên quan và chuyển sang màn Hỏi đáp nếu đang ở màn khác — giống hệt hành vi bấm 1 mục trong "Lịch sử hội thoại" (`R-15`).

## Kịch bản & luồng người dùng

### Luồng chính

Given FE đang chạy (ở bất kỳ màn nào),
When một tín hiệu `FOCUS_CONVERSATION` kèm `conversationId` được phát ra,
Then ứng dụng chuyển sang màn Hỏi đáp (nếu chưa ở đó) và hiển thị đúng hội thoại đó.

### Kịch bản chấp nhận

1. Đang ở màn Cài đặt, tín hiệu `FOCUS_CONVERSATION` phát ra kèm `conversationId` X → chuyển sang màn Hỏi đáp, hội thoại X được tải và hiển thị.
2. Đang ở màn Hỏi đáp nhưng mở hội thoại khác, tín hiệu phát ra → chuyển đúng sang hội thoại X (không cần đổi màn).

### Trường hợp biên

- `conversationId` không tồn tại (đã xoá) → hành vi giống khi bấm vào 1 mục lịch sử đã xoá (không phát sinh xử lý riêng ở hạng mục này).

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI lắng nghe tín hiệu `FOCUS_CONVERSATION` trong suốt vòng đời ứng dụng (không phụ thuộc màn đang mở).
- **FR-002**: Khi nhận tín hiệu, hệ thống PHẢI tải và hiển thị đúng hội thoại theo `conversationId` trong tín hiệu.
- **FR-003**: Nếu đang ở màn khác Hỏi đáp, hệ thống PHẢI tự chuyển sang màn Hỏi đáp.

## Tiêu chí thành công

- **SC-001**: 100% tín hiệu `FOCUS_CONVERSATION` nhận được dẫn tới đúng hội thoại được mở, bất kể đang ở màn nào.

## Giả định

- Tái dùng nguyên cơ chế `pendingConversationId`/`pendingNonce`/`openFromHistory` đã có từ `R-15` (không tạo luồng mở hội thoại song song mới) — tín hiệu từ notification chỉ là một nguồn khác gọi cùng hàm `openFromHistory` mà "Lịch sử hội thoại" đã dùng.

## Ngoài phạm vi

- Gửi OS notification thật và nối click thật trên notification OS — đó là `T-05` (đã ghi nhận còn giới hạn chưa nối click thật; khi nối xong, `FOCUS_CONVERSATION` sẽ tự chạy qua đúng composable này).
- Tuỳ chọn bật/tắt thông báo — đó là `T-07`.
