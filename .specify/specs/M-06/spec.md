# Đặc tả tính năng: Overlay kéo-thả file phủ khung chat

**Mã PBI**: M-06
**Hạng mục lộ trình**: M-06
**Ngày tạo**: 2026-12-28
**Trạng thái**: Nháp

## Mô tả tổng quan

Khi người dùng kéo file thật (từ ngoài trình duyệt/hệ điều hành) vào vùng khung chat của màn Hỏi đáp, hệ thống hiện một lớp phủ (overlay) báo hiệu có thể thả file vào đây. Khi thả file, overlay biến mất và hệ thống phát ra danh sách file vừa thả để các hạng mục khác (F-06) xử lý tiếp. Hạng mục này chỉ lắng nghe sự kiện kéo-thả thật và phát event, chưa xử lý nghiệp vụ file.

## Kịch bản & luồng người dùng

### Luồng chính

1. Người dùng kéo một hoặc nhiều file từ ngoài ứng dụng vào vùng khung chat.
2. Ngay khi file được kéo vào vùng này, overlay phủ lên khung chat xuất hiện, báo hiệu có thể thả file.
3. Người dùng thả file → overlay biến mất, danh sách file thả được phát ra cho nơi khác xử lý.
4. Nếu người dùng kéo file ra khỏi vùng chat mà không thả → overlay biến mất, không có gì được phát ra.

### Kịch bản chấp nhận

1. Given đang ở màn Hỏi đáp, When người dùng kéo file thật vào vùng khung chat (dragenter/dragover), Then overlay hiện đúng theo thiết kế, phủ khung chat.
2. Given overlay đang hiện, When người dùng thả file, Then overlay biến mất và một sự kiện được phát ra kèm danh sách file vừa thả (dạng `File[]`).
3. Given overlay đang hiện, When người dùng kéo file ra khỏi vùng chat (dragleave) mà không thả, Then overlay biến mất và không có sự kiện thả nào được phát ra.
4. Given người dùng kéo một vùng con bên trong khung chat (ví dụ qua lại giữa các phần tử con), When dragenter/dragleave xảy ra liên tục do thay đổi phần tử con, Then overlay không bị nhấp nháy ẩn/hiện sai — vẫn hiện liên tục cho tới khi thật sự rời khỏi vùng chat hoặc thả file.

### Trường hợp biên

- Kéo file vào rồi thả ngay bên ngoài vùng chat (ví dụ vào sidebar) → không hiện overlay, không phát sự kiện thả.
- Kéo nhiều file cùng lúc → overlay vẫn hiện bình thường, sự kiện thả phát ra đủ danh sách tất cả file.
- Kéo một đối tượng không phải file (ví dụ text kéo từ nơi khác trong trang) → không bắt buộc phải lọc ở hạng mục này (việc xử lý/lọc loại file thật do hạng mục xử lý file đảm nhận sau), nhưng overlay không được đứng im vĩnh viễn nếu người dùng thả.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI hiện overlay phủ khung chat ngay khi phát hiện có file đang được kéo vào vùng chat (`dragenter`/`dragover`).
- **FR-002**: Hệ thống PHẢI ẩn overlay khi người dùng kéo file ra khỏi hẳn vùng chat (`dragleave` tới khi rời khỏi toàn bộ vùng, không nhấp nháy khi di chuyển qua các phần tử con bên trong).
- **FR-003**: Hệ thống PHẢI ẩn overlay và phát ra một sự kiện kèm danh sách file (`File[]`) khi người dùng thả file (`drop`) vào vùng chat.
- **FR-004**: Hệ thống KHÔNG được xử lý nội dung/nghiệp vụ của file tại hạng mục này — chỉ phát event với danh sách file thô.
- **FR-005**: Overlay PHẢI hiển thị đúng theo thiết kế prototype đã có (không tạo thiết kế mới).

## Tiêu chí thành công

- **SC-001**: Kéo file thật (giả lập bằng DragEvent trong test) vào vùng chat hiện overlay đúng thiết kế trong 100% lượt thử.
- **SC-002**: Thả file phát ra đúng 1 sự kiện kèm đúng danh sách file đã thả, không lặp/sai số lượng.
- **SC-003**: Kéo ra khỏi vùng chat không thả thì overlay biến mất, không có sự kiện thả nào bị phát nhầm.

## Giả định

- Vùng "khung chat" là khu vực nội dung hội thoại bên trong màn Hỏi đáp (`HoiDapView`) đã dựng ở M-01, không bao gồm sidebar/header.
- Thiết kế overlay tái dùng phong cách overlay kéo-thả đã có ở `sora-dropzone` (C-04) cho nhất quán, không cần thêm artboard thiết kế mới.
- Việc lọc overlay nhấp nháy khi kéo qua các phần tử con xử lý bằng cách đếm số lần dragenter/dragleave (kỹ thuật phổ biến, không cần làm rõ thêm).

## Ngoài phạm vi

- Xử lý/đọc nội dung file, validate loại file, giới hạn kích thước — thuộc các hạng mục xử lý file khác (F-05/F-06...).
- Nối sự kiện này với `sora-dropzone`/`sora-file-chip` thật và API `UploadFile` — thuộc F-06.
