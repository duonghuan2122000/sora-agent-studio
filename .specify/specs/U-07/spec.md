# Đặc tả tính năng: Banner thông báo cập nhật (FE)

**Mã PBI**: U-07
**Hạng mục lộ trình**: U-07
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

`U-06` đã cung cấp IPC `CheckForUpdate()` và event `UPDATE_AVAILABLE`, nhưng chưa có gì ở FE gọi hay hiển thị. Cần một composable gọi `CheckForUpdate()` khi mở app và lắng nghe `UPDATE_AVAILABLE`, cùng một banner hiển thị khi có bản mới, cho người dùng biết và mở link tải.

## Kịch bản & luồng người dùng

### Luồng chính
Khi mở app, hệ thống tự kiểm tra bản cập nhật. Nếu có bản mới hơn, một banner xuất hiện báo "Có bản cập nhật mới vX.Y.Z" kèm nút mở link tải và nút đóng. Nếu không có bản mới, không có gì hiển thị.

### Kịch bản chấp nhận
1. Mở app, có bản mới → banner hiện đúng version mới và nút mở đúng link tải.
2. Mở app, không có bản mới → không hiện banner.
3. Đóng banner → banner biến mất và không tự hiện lại trong cùng phiên làm việc (dù có check lại).
4. Mở app, kiểm tra cập nhật gặp lỗi (mạng/máy chủ) → không hiện banner, không crash/ảnh hưởng các màn khác.

### Trường hợp biên
- App đang ở màn nào cũng phải thấy banner nếu có bản mới — đặt ở cấp khung ứng dụng (`AppShell`), không phải từng view riêng.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI tự gọi kiểm tra cập nhật khi mở app.
- **FR-002**: Khi có bản mới, hệ thống PHẢI hiển thị một banner ở cấp khung ứng dụng, hiện đúng version mới và có hành động mở link tải về.
- **FR-003**: Khi không có bản mới hoặc kiểm tra lỗi, hệ thống KHÔNG được hiển thị banner, không được crash hay ảnh hưởng phần còn lại của app.
- **FR-004**: Người dùng PHẢI đóng được banner; sau khi đóng, banner không tự hiện lại trong cùng phiên làm việc.
- **FR-005**: Giao diện banner PHẢI dùng lại component `sora-*` sẵn có (ví dụ `sora-button`) cho các hành động, theo đúng quy ước component tự build của dự án — không thêm thư viện UI ngoài.

## Tiêu chí thành công

- **SC-001**: Mở app với bản mock "có bản cập nhật" → banner hiện đúng version + link, có thể đóng.
- **SC-002**: Đóng banner → không hiện lại trong cùng phiên (mock lại "có cập nhật" sau khi đóng vẫn không hiện).
- **SC-003**: `vitest run` qua, không phá test cũ.

## Giả định

- "Mở app" nghĩa là khi `AppShell` được mount lần đầu (tương đương lúc app khởi động trong Wails) — không có khái niệm "mở lại tab" như web.
- Không có prototype UI sẵn (`Components.dc.html`) cho banner/toast thông báo cập nhật — tạo component mới `sora-update-banner`, nhưng phần nút bấm bên trong dùng lại `sora-button` đã có (`C-01`), không tạo nút mới.
- Mở link tải dùng cách mở URL ngoài chuẩn của Wails (không tự tải file) — người dùng tự tải/cài bằng tay, đúng phạm vi `U-06`/`U-07` (chưa có `DownloadAndInstall`).

## Ngoài phạm vi

- Tự động tải/cài đặt bản cập nhật.
- Polling định kỳ (chỉ kiểm tra khi mở app).
- Nhớ trạng thái "đã đóng banner" qua các lần mở app khác nhau (chỉ trong phiên hiện tại).
