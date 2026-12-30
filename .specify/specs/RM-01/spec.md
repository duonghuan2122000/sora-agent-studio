# Đặc tả tính năng: Gỡ bỏ tính năng Chỉ số nổi bật

**Mã PBI**: RM-01
**Hạng mục lộ trình**: RM-01
**Ngày tạo**: 2026-12-30
**Trạng thái**: Nháp

## Mô tả tổng quan

Gỡ bỏ hoàn toàn tính năng "Chỉ số nổi bật" (phân tích và hiển thị các điểm đáng chú ý từ file đã tải lên) khỏi màn hình Hỏi đáp, cả phần xử lý phía máy chủ lẫn phần hiển thị trên giao diện. Panel xem nội dung file bên phải (resize, mở file `.md` qua file chip) là tính năng khác, vẫn giữ nguyên và tiếp tục hoạt động bình thường.

## Kịch bản & luồng người dùng

### Luồng chính

Given người dùng đang ở màn hình Hỏi đáp và đã tải/chọn 1 file,
When họ xem khung chat hoặc panel bên phải,
Then họ không còn thấy bất kỳ nút, khối hay nội dung nào liên quan đến "Chỉ số nổi bật" — toàn bộ luồng phân tích và hiển thị chỉ số đó không còn tồn tại trong ứng dụng.

### Kịch bản chấp nhận

1. Mở màn hình Hỏi đáp, tải lên một file bất kỳ → không còn nút hay khối "Chỉ số nổi bật" nào xuất hiện ở bất kỳ đâu trong giao diện.
2. Mở một file `.md` qua file chip (click vào chip đính kèm trong tin nhắn) → panel bên phải vẫn mở đúng, hiển thị đúng nội dung, resize panel vẫn hoạt động như trước.
3. Dùng các chức năng khác của màn hình Hỏi đáp (gửi câu hỏi, xem lịch sử hội thoại, phân trang...) → không bị ảnh hưởng, hoạt động như trước khi gỡ bỏ.

### Trường hợp biên

- Dữ liệu cũ (nếu có) từng lưu kết quả phân tích "Chỉ số nổi bật" trong cơ sở dữ liệu cục bộ: không cần xóa dữ liệu lịch sử đã lưu, chỉ cần ứng dụng không còn đường nào gọi tới hoặc hiển thị tính năng này nữa.

## Yêu cầu chức năng

- **FR-001**: Hệ thống KHÔNG ĐƯỢC cung cấp bất kỳ lối vào nào (nút, menu, phím tắt...) để kích hoạt phân tích "Chỉ số nổi bật" từ giao diện Hỏi đáp.
- **FR-002**: Hệ thống KHÔNG ĐƯỢC hiển thị bất kỳ khối/kết quả nào gắn với "Chỉ số nổi bật", kể cả trạng thái đang xử lý hay lỗi của tính năng đó.
- **FR-003**: Hệ thống PHẢI tiếp tục cho phép người dùng mở và xem nội dung file qua panel bên phải (file chip, resize panel) như trước khi gỡ bỏ.
- **FR-004**: Hệ thống PHẢI tiếp tục hoạt động bình thường ở mọi chức năng khác của màn hình Hỏi đáp (gửi câu hỏi, lịch sử hội thoại, phân trang, tải file...) sau khi gỡ bỏ.

## Tiêu chí thành công

- **SC-001**: Không còn bất kỳ phần tử giao diện nào liên quan "Chỉ số nổi bật" hiển thị trong màn hình Hỏi đáp, ở mọi trạng thái (trống, đang tải file, đã có kết quả).
- **SC-002**: 100% các thao tác xem nội dung file qua panel bên phải (mở file chip, resize) vẫn hoạt động đúng như trước khi gỡ bỏ.
- **SC-003**: Không còn mã nguồn nào tham chiếu tới logic/hàm/kiểu dữ liệu riêng của tính năng "Chỉ số nổi bật" trong toàn bộ codebase.
- **SC-004**: Toàn bộ kiểm thử tự động hiện có của dự án vẫn chạy qua sau khi gỡ bỏ (không hạng mục nào khác bị hỏng).

## Giả định

- Tính năng "Chỉ số nổi bật" không có người dùng cuối thực tế nào đang phụ thuộc (dự án còn ở giai đoạn thi công/prototype) nên gỡ bỏ không cần cơ chế di trú dữ liệu hay cảnh báo người dùng.
- Dữ liệu lịch sử đã lưu (nếu có) liên quan tới tính năng này không cần xóa ngay, chỉ cần không còn mã nào đọc/ghi nó nữa.

## Ngoài phạm vi

- Panel xem nội dung file bên phải (resize, mở file `.md` qua file chip) — thuộc các hạng mục khác (`V-05`/`V-07`), không đụng tới.
- Di trú hoặc dọn dữ liệu lịch sử cũ đã lưu trong cơ sở dữ liệu cục bộ liên quan tới tính năng này.
