# Đặc tả tính năng: Icon khay hệ thống (system tray)

**Mã PBI**: T-01
**Hạng mục lộ trình**: T-01
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

Ứng dụng cần một icon trên khay hệ thống (system tray) để người dùng có thể thu nhỏ ứng dụng xuống khay thay vì đóng hẳn, và mở lại hoặc thoát hẳn từ menu khay.

## Kịch bản & luồng người dùng

### Luồng chính
Khi mở ứng dụng, một icon xuất hiện trên khay hệ thống. Bấm chuột phải (hoặc trái, tuỳ hệ điều hành) vào icon hiện menu gồm "Hiện ứng dụng" và "Thoát hẳn". Chọn "Hiện ứng dụng" đưa cửa sổ chính trở lại màn hình; chọn "Thoát hẳn" đóng hoàn toàn ứng dụng.

### Kịch bản chấp nhận
1. Ứng dụng khởi động → icon khay xuất hiện.
2. Bấm "Hiện ứng dụng" trong menu khay → cửa sổ chính được hiện lại/đưa lên trước.
3. Bấm "Thoát hẳn" trong menu khay → ứng dụng thoát hoàn toàn (không chỉ ẩn).

### Trường hợp biên
- Icon khay thật và việc click menu bằng chuột thật chỉ xác minh được trên máy có GUI thật (môi trường Claude Code cloud không có display thật) — phần này để riêng, không chặn hạng mục.

## Yêu cầu chức năng

- **FR-001**: Ứng dụng PHẢI khởi tạo icon khay hệ thống khi khởi động.
- **FR-002**: Menu khay PHẢI có đúng 2 mục: "Hiện ứng dụng" và "Thoát hẳn".
- **FR-003**: Chọn "Hiện ứng dụng" PHẢI gọi đúng hành động khôi phục cửa sổ chính.
- **FR-004**: Chọn "Thoát hẳn" PHẢI gọi đúng hành động thoát ứng dụng.

## Tiêu chí thành công

- **SC-001**: `go build ./...` qua trên Linux.
- **SC-002**: Unit test dùng mock/interface xác nhận đúng callback được gọi cho từng mục menu, không cần icon tray thật hiện ra.

## Giả định

- Dùng `github.com/energye/systray` (cross-platform, phổ biến với Wails) — đúng như gợi ý trong lộ trình.
- Logic nối callback menu → hành động được tách khỏi lời gọi `systray.Run`/`systray.AddMenuItem` thật, để test được bằng channel/mock mà không cần icon tray thật hay display thật (môi trường cloud không có GUI, theo `wiki/pages/moi-truong-thi-cong.md`).
- Verify icon tray thật hiện đúng trên Windows/macOS/Linux là việc cần máy thật (ghi chú trong lộ trình), ngoài phạm vi hạng mục này.

## Ngoài phạm vi

- Xác minh icon tray hiện đúng bằng mắt trên GUI thật.
- Tuỳ biến icon theo theme sáng/tối hay trạng thái ứng dụng.
