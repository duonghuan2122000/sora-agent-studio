# Đặc tả tính năng: Khôi phục cửa sổ từ tray

**Mã PBI**: T-03
**Hạng mục lộ trình**: T-03
**Ngày tạo**: 2026-12-30
**Trạng thái**: Nháp

## Mô tả tổng quan

Khi cửa sổ ứng dụng đang ẩn xuống khay hệ thống (tray), người dùng cần một cách nữa để đưa cửa sổ trở lại: double-click vào icon tray, bên cạnh cách đã có là bấm "Hiện ứng dụng" trong menu tray.

## Kịch bản & luồng người dùng

### Luồng chính

Given ứng dụng đang chạy nền, cửa sổ đã ẩn xuống khay (sau khi bấm nút đóng, theo `T-02`),
When người dùng double-click vào icon ứng dụng trong khay hệ thống,
Then cửa sổ hiện trở lại đúng như khi bấm "Hiện ứng dụng" trong menu tray — hiện lên, không còn ở trạng thái thu nhỏ, và nhận focus.

### Kịch bản chấp nhận

1. Cửa sổ đang ẩn, double-click icon tray → cửa sổ hiện lại, không bị thu nhỏ, nhận focus — giống hệt hành vi bấm "Hiện ứng dụng" (`T-01`).
2. Cửa sổ đang hiện sẵn (không ẩn), double-click icon tray → không có lỗi hay hành vi bất thường, cửa sổ vẫn hiện bình thường.
3. Bấm "Hiện ứng dụng" trong menu tray — hành vi đã có từ `T-01`, không thay đổi bởi hạng mục này.

### Trường hợp biên

- Double-click liên tiếp nhiều lần khi cửa sổ đã hiện: không gây lỗi hay hành vi lặp bất thường.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI khôi phục cửa sổ (hiện lại, khỏi trạng thái thu nhỏ, nhận focus) khi người dùng double-click vào icon tray.
- **FR-002**: Hệ thống PHẢI không phát sinh lỗi khi double-click icon tray trong lúc cửa sổ đã đang hiện sẵn.

## Tiêu chí thành công

- **SC-001**: Double-click icon tray khi cửa sổ đang ẩn khôi phục đúng cửa sổ trong 100% trường hợp.
- **SC-002**: Double-click icon tray khi cửa sổ đang hiện không gây lỗi hay crash ứng dụng.

## Giả định

- Hành vi khôi phục cửa sổ qua double-click icon phải giống hệt hành vi khôi phục qua menu "Hiện ứng dụng" đã có từ `T-01` (cùng một thao tác khôi phục, chỉ khác cách kích hoạt) — không cần một luồng khôi phục riêng biệt.
- "Không lỗi khi cửa sổ đã đang hiện sẵn" dựa vào việc các lệnh khôi phục cửa sổ của nền tảng Wails vốn an toàn khi gọi lại trên cửa sổ đã hiện (đã đúng từ `T-01`, không cần thêm logic kiểm tra trạng thái trước khi gọi).

## Ngoài phạm vi

- Thay đổi hành vi menu "Hiện ứng dụng"/"Thoát hẳn" hay override đóng cửa sổ — đã xong ở `T-01`/`T-02`, không đụng lại.
- Theo dõi trạng thái ẩn/hiện cửa sổ để phục vụ OS notification (`T-04`, hạng mục khác).
