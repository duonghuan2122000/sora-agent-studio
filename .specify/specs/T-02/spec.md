# Đặc tả tính năng: Ẩn thay vì thoát khi đóng cửa sổ

**Mã PBI**: T-02
**Hạng mục lộ trình**: T-02
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

Khi người dùng bấm nút đóng (X) trên cửa sổ chính, ứng dụng không nên thoát hẳn mà chỉ ẩn xuống khay hệ thống (đã có từ `T-01`) — để các tác vụ nền (ví dụ đang chờ model trả lời) không bị ngắt giữa chừng. App chỉ thoát thật khi người dùng chủ động chọn "Thoát hẳn" từ menu khay.

## Kịch bản & luồng người dùng

### Luồng chính
Người dùng bấm nút X trên cửa sổ chính → cửa sổ ẩn xuống khay thay vì ứng dụng thoát. Người dùng chọn "Hiện ứng dụng" từ khay (`T-01`) để mở lại. Người dùng chọn "Thoát hẳn" từ khay → ứng dụng thoát thật.

### Kịch bản chấp nhận
1. Bấm nút X trên cửa sổ chính → cửa sổ ẩn đi, tiến trình ứng dụng vẫn chạy (không thoát).
2. Chọn "Thoát hẳn" từ khay → ứng dụng thoát thật, không đi qua đường ẩn cửa sổ.

### Trường hợp biên
- Xác minh hành vi X thật trên cửa sổ GUI thật chỉ làm được trên máy thật (môi trường cloud không có display thật) — để riêng, không chặn hạng mục.

## Yêu cầu chức năng

- **FR-001**: Khi người dùng bấm nút đóng cửa sổ, hệ thống PHẢI chặn việc đóng mặc định và ẩn cửa sổ thay vào đó.
- **FR-002**: Chọn "Thoát hẳn" từ khay (`T-01`) PHẢI vẫn thoát ứng dụng thật, không đi qua đường ẩn cửa sổ.

## Tiêu chí thành công

- **SC-001**: Unit test giả lập sự kiện đóng cửa sổ → xác nhận đóng mặc định bị chặn và hàm ẩn cửa sổ được gọi.
- **SC-002**: Hành động "Thoát hẳn" (đã có từ `T-01`) vẫn gọi đúng hàm thoát, không bị ảnh hưởng bởi thay đổi này.

## Giả định

- Lộ trình ghi API theo Wails v2 (`OnBeforeClose`, `runtime.WindowHide`/`Quit`) nhưng dự án đã migrate sang Wails v3 (`W-01..W-03`) — dùng đúng API v3 tương đương: `WebviewWindow.OnWindowEvent(events.Common.WindowClosing, ...)` + `WindowEvent.Cancel()` + `WebviewWindow.Hide()`.
- Logic nối sự kiện đóng → ẩn cửa sổ đặt trong `internal/tray` (cùng package đã có `WireMenu`/`WindowController` từ `T-01`) để test bằng mock, không cần app/window Wails thật.

## Ngoài phạm vi

- Xác minh hành vi X thật bằng mắt trên GUI thật.
