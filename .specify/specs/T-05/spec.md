# Đặc tả tính năng: Gửi OS notification khi có câu trả lời mới

**Mã PBI**: T-05
**Hạng mục lộ trình**: T-05
**Ngày tạo**: 2026-12-30
**Trạng thái**: Nháp

## Mô tả tổng quan

Khi `T-04` phát tín hiệu nội bộ (câu trả lời hoàn tất lúc cửa sổ ẩn), hệ thống gửi một thông báo hệ điều hành (desktop notification) kèm tiêu đề và preview. Bấm vào thông báo đó khôi phục cửa sổ và tự động mở đúng hội thoại liên quan.

## Kịch bản & luồng người dùng

### Luồng chính

Given cửa sổ đang ẩn và một câu trả lời vừa hoàn tất (tín hiệu `T-04` đã phát),
When hệ thống nhận tín hiệu đó,
Then một thông báo hệ điều hành hiện ra với tiêu đề và đoạn preview câu trả lời.

### Kịch bản chấp nhận

1. Tín hiệu nội bộ phát ra (cửa sổ ẩn, trả lời xong) → đúng 1 thông báo OS được gửi, tiêu đề + nội dung khớp preview nhận được.
2. Người dùng bấm vào thông báo → cửa sổ được khôi phục (hiện lại, khỏi minimize, focus — tái dùng hành vi `T-03`) rồi hệ thống phát tiếp một tín hiệu IPC cho FE biết cần focus đúng hội thoại nào.

### Trường hợp biên

- Gửi notification thất bại (hệ điều hành/thư viện báo lỗi) → không làm crash app, chỉ bỏ qua.
- Click notification khi cửa sổ đã đang hiện sẵn → khôi phục cửa sổ vẫn chạy bình thường (không lỗi, không hiệu ứng bất thường), tín hiệu focus hội thoại vẫn phát ra.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI gửi một thông báo hệ điều hành mỗi khi nhận tín hiệu nội bộ từ `T-04`, với tiêu đề và nội dung lấy từ tín hiệu đó.
- **FR-002**: Lỗi khi gửi thông báo KHÔNG ĐƯỢC làm gián đoạn luồng xử lý câu trả lời (`SendMessage` vẫn phải trả về bình thường).
- **FR-003**: Khi người dùng bấm vào thông báo, hệ thống PHẢI khôi phục cửa sổ (giống hành vi "Hiện ứng dụng"/double-click tray của `T-01`/`T-03`).
- **FR-004**: Sau khi khôi phục cửa sổ do click notification, hệ thống PHẢI phát một tín hiệu IPC cho FE kèm đúng ID hội thoại liên quan, để FE tự focus đúng hội thoại (tiêu thụ ở `T-06`, ngoài phạm vi hạng mục này).

## Tiêu chí thành công

- **SC-001**: 100% lần tín hiệu nội bộ `T-04` phát ra khi cửa sổ ẩn dẫn tới đúng 1 thông báo OS được gửi.
- **SC-002**: 100% lần bấm vào thông báo khôi phục đúng cửa sổ và phát đúng 1 tín hiệu IPC kèm đúng `conversationID`.

## Giả định

- Thư viện thông báo gốc cross-platform: `gen2brain/beeep` (gợi ý sẵn trong lộ trình) — chạy được trên Linux không cần GUI thật đã xác nhận (build/chạy thử `beeep.Notify` qua `go run` thành công trong môi trường này, dùng D-Bus/`esiqveland/notify`, không cần CGO).
- Tên hằng số event IPC mới: `FOCUS_CONVERSATION` (`focus:conversation`), theo đúng quy ước file `events.go`/`events.ts` đã có.
- Việc gửi notification là best-effort — không cần retry khi thất bại (ví dụ môi trường không có D-Bus session, không có server thông báo).

## Ngoài phạm vi

- FE lắng nghe `FOCUS_CONVERSATION` để chuyển route/active conversation — đó là `T-06`.
- Tuỳ chọn bật/tắt thông báo trong Cài đặt — đó là `T-07`.
- Nội dung/định dạng preview (đã cắt ngắn ở `T-04`) — không đổi lại ở đây.
