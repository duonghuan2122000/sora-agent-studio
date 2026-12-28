# Đặc tả tính năng: Chọn kết nối thật ở header Hỏi đáp

**Mã PBI**: R-02
**Hạng mục lộ trình**: R-02
**Ngày tạo**: 2026-12-28
**Trạng thái**: Nháp

## Mô tả tổng quan

Dropdown chọn model ở header màn Hỏi đáp hiện hiển thị 3 lựa chọn mock cố định và không liên kết với dữ liệu thật. Tính năng này thay dropdown đó bằng danh sách kết nối model thật đã lưu trong Cài đặt, và khi người dùng chọn một kết nối khác, câu hỏi tiếp theo phải dùng đúng kết nối đó.

## Kịch bản & luồng người dùng

### Luồng chính

Người dùng đã lưu sẵn ít nhất một kết nối model trong màn Cài đặt. Khi mở màn Hỏi đáp, dropdown ở header hiển thị đúng danh sách các kết nối đó (tên kết nối), với kết nối đang là mặc định được chọn sẵn. Người dùng chọn một kết nối khác trong dropdown → hệ thống ghi nhận lựa chọn này làm kết nối mặc định mới. Lần gửi câu hỏi tiếp theo sẽ dùng đúng kết nối vừa chọn.

### Kịch bản chấp nhận

1. Given đã có ≥1 kết nối lưu trong Cài đặt, When mở màn Hỏi đáp, Then dropdown header hiển thị đúng danh sách tên các kết nối đó (không còn 3 lựa chọn mock cũ), kết nối đang mặc định được chọn sẵn.
2. Given dropdown đang hiển thị, When người dùng chọn một kết nối khác, Then lựa chọn được lưu làm mặc định mới; lần gửi câu hỏi kế tiếp dùng đúng kết nối/model vừa chọn.
3. Given người dùng đã đổi kết nối mặc định và đóng app, When mở lại app, Then dropdown hiển thị đúng kết nối đang là mặc định (không quay lại lựa chọn cũ).

### Trường hợp biên

- Chưa có kết nối nào được lưu trong Cài đặt → dropdown hiển thị trạng thái rỗng hợp lý (không crash, không hiện 3 model mock cũ).
- Đổi kết nối thất bại (lỗi khi lưu) → không làm mất lựa chọn đang hiển thị trên dropdown một cách âm thầm; người dùng biết có lỗi.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI tải danh sách kết nối đã lưu thật (không mock) để hiển thị trong dropdown header màn Hỏi đáp.
- **FR-002**: Hệ thống PHẢI chọn sẵn trong dropdown đúng kết nối đang là mặc định hiện tại.
- **FR-003**: Khi người dùng chọn một kết nối khác trong dropdown, hệ thống PHẢI đặt kết nối đó làm mặc định mới trước khi gửi câu hỏi kế tiếp.
- **FR-004**: Mở lại ứng dụng, dropdown PHẢI phản ánh đúng kết nối đang là mặc định tại thời điểm đó (không dùng lại lựa chọn cũ trong bộ nhớ UI).

## Tiêu chí thành công

- **SC-001**: Dropdown header hiển thị đúng danh sách kết nối đã lưu trong Cài đặt, không rỗng khi đã có kết nối, và không còn 3 model mock cũ.
- **SC-002**: Sau khi chọn 1 kết nối khác trong dropdown, câu hỏi gửi tiếp theo dùng đúng kết nối/model vừa chọn.
- **SC-003**: Mở lại app, dropdown hiển thị đúng kết nối đang là mặc định.

## Giả định

- Việc "chọn kết nối" ở header áp dụng cho toàn app (đặt làm mặc định chung), không phải lựa chọn riêng theo từng phiên hội thoại — vì cơ chế gửi câu hỏi hiện tại chỉ dùng kết nối mặc định duy nhất, không nhận tham số chọn kết nối theo phiên.
- Khi chưa có kết nối nào, dropdown hiển thị rỗng hoặc một dòng placeholder dạng "Chưa có kết nối" — không coi là lỗi chặn (out of scope việc điều hướng sang Cài đặt).

## Ngoài phạm vi

- Cho phép chọn kết nối khác nhau cho từng phiên hội thoại riêng biệt.
- Sửa logic BE `SendMessage`/`connections.GetDefault()` (đã có sẵn, dùng nguyên).
- Các mock khác ở sidebar/header (lịch sử hội thoại, nút phiên mới) — thuộc hạng mục khác (R-01).
