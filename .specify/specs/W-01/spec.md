# Đặc tả tính năng: Checklist migration Wails v2 → v3

**Mã PBI**: W-01
**Hạng mục lộ trình**: W-01
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

Trước khi nâng khung ứng dụng từ Wails v2 sang Wails v3 (làn `W`), đội cần một bản checklist liệt kê đầy đủ mọi điểm khác biệt API ảnh hưởng tới mã hiện có. Hạng mục này chỉ lập checklist, chưa sửa mã.

## Kịch bản & luồng người dùng

### Luồng chính
Lập trình viên mở checklist, đối chiếu từng dòng với code hiện tại, và biết chính xác phải sửa gì ở bước `W-02` (entrypoint) và `W-03` (binding FE).

### Kịch bản chấp nhận
1. Checklist liệt kê từng điểm trong `app/core/main.go` cần chuyển (khởi tạo app, options, startup, bind).
2. Checklist liệt kê từng nhóm runtime đang dùng trong `app/core/app.go` (sự kiện, hộp thoại chọn/lưu file, hiện/ẩn cửa sổ, thoát) và trạng thái đã đối chiếu của từng nhóm.
3. Mỗi điểm có trạng thái rõ: `đã xác nhận` (có nguồn) hoặc `chưa xác nhận` (cần đối chiếu thêm). Không điền thông tin chưa có nguồn.

### Trường hợp biên
- Trang migration guide chính thức không đọc được (lỗi 403 khi tự động tải) → checklist ghi rõ phần chưa xác nhận, không suy đoán.

## Yêu cầu chức năng

- **FR-001**: Checklist PHẢI liệt kê từng điểm trong `app/core/main.go` cần đổi khi chuyển sang v3.
- **FR-002**: Checklist PHẢI liệt kê từng hàm `runtime.*` đang dùng trong `app/core/app.go` và ánh xạ sang cách gọi v3 (hoặc đánh dấu chưa xác nhận).
- **FR-003**: Checklist PHẢI nêu các method bind hiện có (`app/core/app.go`) phải giữ nguyên hợp đồng IPC.
- **FR-004**: Checklist PHẢI nêu thay đổi ở phía frontend (`app/ui/wailsjs/`) và CLI/build (`wails3`).
- **FR-005**: Mỗi mục PHẢI có trạng thái `đã xác nhận` hoặc `chưa xác nhận`.

## Tiêu chí thành công

- **SC-001**: Một người đọc checklist biết được toàn bộ điểm cần sửa ở `W-02` và `W-03` mà không cần đọc lại code từ đầu.
- **SC-002**: Không có mục nào ghi là đã xác nhận mà thiếu nguồn.

## Giả định

- Hạng mục này không chạy `wails3` thật (môi trường cloud không có CLI v3) — chỉ lập checklist.
- Nguồn chính là migration guide chính thức; nếu không đọc được, phần còn lại được đánh dấu `chưa xác nhận`.

## Ngoài phạm vi

- Sửa code `app/core` hoặc `app/ui` (thuộc `W-02`, `W-03`).
- Cài hoặc chạy `wails3`.
