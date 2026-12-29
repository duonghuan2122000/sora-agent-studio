# Đặc tả tính năng: Co giãn width panel xem file

**Mã PBI**: V-07
**Hạng mục lộ trình**: V-07
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

Panel bên phải hiện nội dung file (mở khi bấm chip file trong khung chat) hiện có bề rộng cố định. Cho phép người dùng kéo cạnh trái của panel để tự chỉnh bề rộng theo ý muốn, giữ nguyên trong suốt phiên làm việc.

## Kịch bản & luồng người dùng

### Luồng chính

Người dùng mở panel xem nội dung file, nội dung dài/bảng rộng khó đọc ở bề rộng mặc định → đặt chuột vào cạnh trái panel, kéo sang trái để panel rộng ra (hoặc kéo phải để thu hẹp lại) → panel đổi bề rộng theo đúng vị trí chuột.

### Kịch bản chấp nhận

1. Kéo cạnh trái panel sang trái → panel rộng ra tương ứng.
2. Kéo cạnh trái panel sang phải → panel hẹp lại tương ứng.
3. Mở panel khác (file khác, hoặc "Chỉ số nổi bật") trong cùng phiên → vẫn giữ đúng bề rộng vừa chỉnh, không quay lại mặc định.
4. Đóng rồi mở lại panel trong cùng phiên → vẫn giữ bề rộng đã chỉnh.

### Trường hợp biên

- Kéo vượt quá giới hạn hợp lý (quá hẹp khiến nội dung không đọc được, hoặc quá rộng khiến khung chat gần như biến mất) → bề rộng dừng lại ở giới hạn, không kéo quá được.
- Tắt và mở lại ứng dụng → không bắt buộc nhớ lại bề rộng đã chỉnh (chỉ cần giữ trong phiên làm việc hiện tại).

## Yêu cầu chức năng

- **FR-001**: Giao diện PHẢI cho phép người dùng kéo cạnh trái của panel xem nội dung để đổi bề rộng.
- **FR-002**: Bề rộng panel PHẢI được giới hạn trong một khoảng tối thiểu/tối đa hợp lý, không cho kéo vượt quá.
- **FR-003**: Bề rộng đã chỉnh PHẢI được giữ nguyên cho các lần mở panel tiếp theo trong cùng phiên làm việc (dù đóng/mở lại, hay đổi sang xem nội dung khác).

## Tiêu chí thành công

- **SC-001**: Người dùng kéo cạnh trái panel và thấy bề rộng đổi theo thời gian thực, mượt, đúng theo vị trí chuột.
- **SC-002**: Bề rộng không bao giờ vượt ra ngoài khoảng tối thiểu/tối đa đã định, trong mọi thao tác kéo.

## Giả định

- Không cần lưu bề rộng qua lần khởi động ứng dụng sau — chỉ cần giữ trong phiên làm việc hiện tại (giảm phạm vi, không cần lưu vào cài đặt/DB).
- Áp dụng cho panel bên phải dùng chung giữa "Chỉ số nổi bật" và nội dung file (đã có từ `V-05`) — không tạo panel riêng.

## Ngoài phạm vi

- Lưu bề rộng panel qua các lần mở ứng dụng khác nhau (persist vào Cài đặt).
- Resize cho các khu vực/panel khác ngoài panel này.
