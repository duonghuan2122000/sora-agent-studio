# Đặc tả tính năng: Parser Excel

**Mã PBI**: F-01
**Hạng mục lộ trình**: F-01
**Ngày tạo**: 2026-12-28
**Trạng thái**: Nháp

## Mô tả tổng quan

Khi người dùng nạp một file Excel (`.xlsx` hoặc `.csv`) vào ứng dụng, hệ thống đọc nội dung file theo từng sheet, giữ nguyên cấu trúc hàng/cột, và trả về một cấu trúc dữ liệu trung gian để các bước xử lý sau (hiển thị, chuyển đổi sang `.md`, phân tích) dùng chung, không cần biết chi tiết định dạng file gốc.

## Kịch bản & luồng người dùng

### Luồng chính

Given người dùng đã chọn một file `.xlsx` hợp lệ gồm nhiều sheet,
When hệ thống đọc file,
Then hệ thống trả về danh sách các sheet, mỗi sheet có tên và toàn bộ dữ liệu hàng/cột tương ứng, đúng thứ tự như trong file gốc.

### Kịch bản chấp nhận

1. File `.xlsx` có 1 sheet, dữ liệu dạng bảng đơn giản (chữ, số) → trả về đúng 1 sheet với đầy đủ hàng/cột, đúng thứ tự.
2. File `.xlsx` có nhiều sheet → trả về đủ số sheet, đúng tên và đúng thứ tự xuất hiện trong file.
3. File `.csv` → được coi như 1 sheet duy nhất, tên sheet lấy theo tên file (không gồm phần mở rộng).
4. Sheet có ô trống xen giữa các ô có dữ liệu → ô trống được giữ lại đúng vị trí (không bị dịch cột), biểu diễn bằng chuỗi rỗng.
5. Sheet có ô chứa số hoặc ngày tháng → giá trị được biểu diễn dưới dạng chuỗi văn bản hiển thị hợp lý (ví dụ số giữ nguyên dạng số, ngày theo định dạng dễ đọc), không làm mất hoặc sai lệch dữ liệu gốc.

### Trường hợp biên

- File rỗng (không có sheet nào hoặc sheet không có hàng nào) → trả về danh sách rỗng hoặc sheet có 0 hàng, không gây lỗi.
- Sheet có các hàng với số cột không đều nhau → mỗi hàng giữ đúng số cột thực tế của nó, không tự thêm/bớt ô.
- File không đúng định dạng `.xlsx`/`.csv` hoặc bị hỏng → trả về lỗi rõ ràng, không làm crash tiến trình đọc file.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI đọc được file `.xlsx` và trả về dữ liệu theo từng sheet.
- **FR-002**: Hệ thống PHẢI đọc được file `.csv` và trả về dữ liệu dưới dạng một sheet duy nhất.
- **FR-003**: Hệ thống PHẢI giữ nguyên thứ tự sheet, thứ tự hàng, thứ tự cột như trong file gốc.
- **FR-004**: Hệ thống PHẢI giữ lại ô trống đúng vị trí trong hàng, không làm lệch cột.
- **FR-005**: Hệ thống PHẢI báo lỗi rõ ràng khi file không đọc được (sai định dạng, hỏng, không tồn tại), không được làm crash tiến trình gọi.

## Tiêu chí thành công

- **SC-001**: Với file Excel mẫu có nhiều sheet, 100% số sheet và đúng tên sheet được trả về, đúng thứ tự.
- **SC-002**: Với sheet có ô trống/số/ngày tháng, dữ liệu đọc ra khớp 100% với nội dung gốc khi so sánh thủ công.
- **SC-003**: File `.csv` mẫu được đọc thành công và xem như một sheet hợp lệ.
- **SC-004**: File hỏng/sai định dạng trả về thông báo lỗi thay vì làm treo hoặc crash chương trình.

## Giả định

- "Trả về struct trung gian" là bước xử lý nội bộ (chưa qua IPC ra UI), vì vậy đặc tả này không mô tả giao diện người dùng.
- Giá trị ô được biểu diễn dưới dạng văn bản (không phân biệt kiểu số/ngày thành kiểu dữ liệu riêng) vì đây là tầng đọc dữ liệu trung gian dùng chung cho bước chuyển đổi `.md` ở hạng mục khác (D-01).
- File Excel có công thức: lấy giá trị đã tính sẵn (kết quả hiển thị), không tính lại công thức.

## Ngoài phạm vi

- Giao diện kéo-thả/chọn file (thuộc hạng mục khác, ví dụ F-05).
- Chuyển đổi sang Markdown (thuộc hạng mục D-01).
- Xử lý file Excel có mật khẩu bảo vệ hoặc file quá lớn cần đọc theo chunk.
