# Đặc tả tính năng: IPC kiểm tra cập nhật

**Mã PBI**: U-06
**Hạng mục lộ trình**: U-06
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

`U-04`/`U-05` đã cấu hình `app.Updater` kiểm tra bản mới từ GitHub Releases và xác thực chữ ký, nhưng chưa có cách nào cho giao diện (FE) chủ động gọi kiểm tra hoặc được báo khi có bản mới. Cần thêm một method IPC để FE gọi kiểm tra cập nhật, và một event để Core chủ động báo khi phát hiện bản mới.

## Kịch bản & luồng người dùng

### Luồng chính
FE gọi method kiểm tra cập nhật. Nếu có bản mới hơn version hiện tại, Core phát một event kèm version mới và link tải về; FE có thể lắng nghe event này để hiển thị thông báo (việc hiển thị UI không thuộc phạm vi hạng mục này).

### Kịch bản chấp nhận
1. Gọi kiểm tra cập nhật khi có bản mới hơn → Core phát event kèm đúng version mới và link tải về.
2. Gọi kiểm tra cập nhật khi đã là bản mới nhất (không có bản mới hơn) → không phát event, không báo lỗi.
3. Gọi kiểm tra cập nhật khi gặp lỗi mạng/máy chủ → trả lỗi rõ ràng cho FE, không phát event, không crash app.

### Trường hợp biên
- Updater chưa cấu hình được lúc khởi động (ví dụ lỗi `update.Config`, đã log warning ở `U-04`) → method kiểm tra cập nhật vẫn phải trả lỗi rõ ràng thay vì panic/nil pointer.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI cung cấp một method IPC để FE chủ động yêu cầu kiểm tra bản cập nhật mới.
- **FR-002**: Khi kiểm tra phát hiện bản mới hơn version hiện tại, hệ thống PHẢI phát một event kèm version mới và link tải về binary tương ứng nền tảng hiện tại.
- **FR-003**: Khi không có bản mới hơn, hệ thống KHÔNG được phát event báo có bản mới.
- **FR-004**: Khi kiểm tra gặp lỗi (mạng, máy chủ, cấu hình), method IPC PHẢI trả lỗi rõ ràng cho FE, không làm app crash.
- **FR-005**: Hợp đồng dữ liệu (tên method, tên event, cấu trúc payload) PHẢI định nghĩa đồng thời ở phía Go (`types.go`/`events.go`) và phía TypeScript (`types.ts`/`events.ts`), đúng quy ước IPC của dự án.

## Tiêu chí thành công

- **SC-001**: Build Go (`go build ./...`) qua, không lỗi.
- **SC-002**: `vue-tsc --noEmit` qua, không lỗi kiểu dữ liệu phía FE.
- **SC-003**: Unit test xác nhận: có bản mới → method trả đúng event với version/link; không có bản mới → không phát event; lỗi mạng → trả lỗi, không crash.

## Giả định

- Method IPC đặt tên `CheckForUpdate()`, không nhận tham số, trả về kết quả kiểm tra (có bản mới hay không) để FE dùng ngay mà không bắt buộc phải lắng nghe event — event dùng cho trường hợp Core muốn chủ động báo (ví dụ polling định kỳ sau này, ngoài phạm vi hạng mục này).
- Link tải về lấy từ asset GitHub Release đúng nền tảng hiện tại (Linux/macOS/Windows) — do provider GitHub của `app.Updater` đã tự chọn asset đúng nền tảng khi build.
- Chưa tự động polling định kỳ — FE/Core chỉ kiểm tra khi được gọi tường minh (polling định kỳ là việc của `Config.CheckInterval`, ngoài phạm vi).

## Ngoài phạm vi

- UI hiển thị thông báo cập nhật, nút "Cài đặt ngay" — chỉ làm phần IPC + event.
- Tải/cài đặt bản cập nhật tự động (`DownloadAndInstall`).
- Polling định kỳ tự động kiểm tra cập nhật.
