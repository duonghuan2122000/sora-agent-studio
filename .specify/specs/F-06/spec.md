# Đặc tả tính năng: Nối nạp file thật vào Hỏi đáp

**Mã PBI**: F-06
**Hạng mục lộ trình**: F-06
**Ngày tạo**: 2026-12-28
**Trạng thái**: Nháp

## Mô tả tổng quan

Màn Hỏi đáp hiện chỉ hiển thị danh sách "File trong phiên này" bằng dữ liệu mock và overlay kéo-thả chỉ phát ra danh sách `File[]` chưa xử lý gì. Tính năng này nối kéo-thả/chọn file thật với IPC nạp file thật của backend, để file xuất hiện ngay trong sidebar với trạng thái tiến độ lấy từ event thật, không còn dữ liệu giả.

## Kịch bản & luồng người dùng

### Luồng chính

1. Người dùng đang ở màn Hỏi đáp, kéo một file PDF/Word/Excel từ máy tính thả vào vùng chat (hoặc bấm nút đính kèm/khu vực chọn file để mở hộp thoại chọn file).
2. Ứng dụng gửi từng file tới backend để nạp.
3. Ngay khi backend bắt đầu xử lý, file xuất hiện trong "File trong phiên này" với trạng thái "đang xử lý".
4. Khi backend xử lý xong, trạng thái cập nhật thành đã xong (hoặc báo lỗi nếu nạp thất bại), không cần người dùng tải lại trang.

### Kịch bản chấp nhận

1. Kéo-thả một file hợp lệ vào vùng chat → file xuất hiện ngay trong sidebar với trạng thái "đang xử lý", sau đó chuyển sang trạng thái đã xong khi backend báo hoàn tất.
2. Chọn file từ hộp thoại chọn file (không kéo-thả) → kết quả tương tự kịch bản 1.
3. Kéo-thả nhiều file cùng lúc → mỗi file có dòng trạng thái riêng, cập nhật độc lập theo đúng file của nó.
4. Nạp một file bị lỗi (ví dụ định dạng không hỗ trợ) → sidebar hiển thị trạng thái lỗi cho đúng file đó, không chặn các file khác đang xử lý.

### Trường hợp biên

- Thả file khi danh sách "File trong phiên này" đang trống → danh sách khởi tạo và hiển thị đúng file vừa thả.
- Thả cùng một file (trùng tên) hai lần → mỗi lần nạp tạo một dòng riêng theo đúng lần nạp đó (không gộp, không ghi đè).
- Event tiến trình của một file đến sau khi người dùng đã rời khỏi phiên/màn hình khác rồi quay lại → không bắt buộc đồng bộ lại lịch sử cũ trong phạm vi hạng mục này (xem Ngoài phạm vi).

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI gọi nạp file thật (không mock) khi người dùng thả file vào vùng chat hoặc chọn file qua hộp thoại chọn file.
- **FR-002**: Hệ thống PHẢI hiển thị mỗi file đã thả/chọn thành một mục trong "File trong phiên này" ngay khi bắt đầu nạp, không chờ nạp xong mới hiển thị.
- **FR-003**: Hệ thống PHẢI cập nhật trạng thái của từng file trong sidebar ("đang xử lý" → đã xong, hoặc lỗi) dựa trên sự kiện tiến trình thật phát ra từ backend, không dùng dữ liệu giả định.
- **FR-004**: Khi nạp nhiều file cùng lúc, hệ thống PHẢI cập nhật trạng thái từng file độc lập, không để trạng thái của file này ảnh hưởng tới file khác.
- **FR-005**: Khi nạp một file thất bại, hệ thống PHẢI hiển thị rõ trạng thái lỗi cho đúng file đó mà không làm gián đoạn các file đang xử lý khác.

## Tiêu chí thành công

- **SC-001**: Kéo-thả hoặc chọn một file thật từ máy → file xuất hiện trong sidebar "File trong phiên này" trong vòng chưa đầy 1 giây, không còn danh sách mock cứng.
- **SC-002**: Trạng thái hiển thị trong sidebar (đang xử lý/đã xong/lỗi) luôn khớp với tiến độ xử lý thật ở backend tại mọi thời điểm quan sát được.
- **SC-003**: Thả đồng thời từ 2 file trở lên, cả hai đều lên sidebar và cập nhật trạng thái đúng theo đúng file của nó, không bị lẫn hoặc mất file nào.

## Giả định

- Vùng kéo-thả dùng tiếp `sora-drag-overlay` + listener đã có ở `useFileDragOverlay` (M-06) trên khung chat; nút đính kèm ở thanh nhập liệu dùng `sora-dropzone`/hộp thoại chọn file hệ điều hành để lấy đường dẫn file thật, theo đúng tham chiếu C-04/M-06 trong lộ trình.
- Backend nạp file qua IPC đã có sẵn ở F-05 (nhận đường dẫn, trả metadata, phát event tiến trình `file:parsing-started`/`file:parsing-done`); hạng mục này chỉ nối phía giao diện, không đổi hợp đồng IPC hay thêm event mới.
- Danh sách "File trong phiên này" chỉ tồn tại trong phiên hiện tại trên giao diện (không yêu cầu nạp lại từ DB khi mở lại ứng dụng) — việc hiển thị lại lịch sử file của một phiên hội thoại cũ thuộc hạng mục khác.
- Trạng thái lỗi hiển thị dạng nhãn ngắn (ví dụ "Lỗi") kèm có thể xem được qua tiêu đề/tooltip; không yêu cầu màn hình chi tiết lỗi riêng.

## Ngoài phạm vi

- Xoá/huỷ một file đang nạp dở (nút xoá trên `sora-file-chip` chỉ áp dụng cho file đã xong, hành vi huỷ giữa chừng không thuộc hạng mục này).
- Đồng bộ lại danh sách file khi mở lại một phiên hội thoại cũ (tải lịch sử file từ DB).
- Giới hạn loại file/kích thước file phía giao diện (đã xử lý ở backend từ F-01…F-05).
