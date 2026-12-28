# Đặc tả tính năng: Tải file lên để phân tích (IPC UploadFile)

**Mã PBI**: F-05
**Hạng mục lộ trình**: F-05
**Ngày tạo**: 2026-12-28
**Trạng thái**: Nháp

## Mô tả tổng quan

Khi người dùng đưa một file (PDF/Word/Excel) vào phiên làm việc, hệ thống nhận đường dẫn file, ghi nhận file đó vào phiên (lưu thông tin cơ bản của file để tra cứu lại), tự động chọn đúng bộ đọc theo loại file, và báo cho giao diện biết tiến trình đang xử lý đến đâu (bắt đầu/kết thúc) để người dùng thấy trạng thái thay vì màn hình đứng im.

## Kịch bản & luồng người dùng

### Luồng chính

Given người dùng đã chọn một file hợp lệ (`.xlsx`, `.csv`, `.docx`, hoặc `.pdf`) để nạp vào phiên làm việc,
When hệ thống nhận đường dẫn file đó,
Then hệ thống ghi nhận thông tin file vào phiên làm việc, thông báo "bắt đầu xử lý", chọn đúng bộ đọc tương ứng với loại file, đọc nội dung, rồi thông báo "đã xử lý xong" kèm kết quả hoặc lỗi nếu có.

### Kịch bản chấp nhận

1. Người dùng nạp file `.xlsx` → hệ thống chọn bộ đọc Excel, ghi nhận file vào phiên, phát tín hiệu bắt đầu rồi hoàn tất xử lý.
2. Người dùng nạp file `.docx` → hệ thống chọn bộ đọc Word, luồng tương tự.
3. Người dùng nạp file `.pdf` → hệ thống chọn bộ đọc PDF, luồng tương tự.
4. Người dùng nạp file `.csv` → được xử lý như Excel (cùng bộ đọc).
5. Người dùng nạp file có định dạng không được hỗ trợ (ví dụ `.txt`, `.png`) → hệ thống báo lỗi rõ ràng, không ghi nhận file vào phiên như thành công, không crash.

### Trường hợp biên

- Đường dẫn file không tồn tại hoặc không đọc được (quyền truy cập, file bị xóa giữa chừng) → báo lỗi rõ ràng, không để hệ thống treo.
- Đuôi file viết hoa/thường lẫn lộn (`.XLSX`, `.Pdf`) → vẫn nhận diện đúng loại.
- Nạp cùng một file nhiều lần trong một phiên → mỗi lần nạp được ghi nhận như một bản ghi file riêng (không yêu cầu gộp/loại trùng ở hạng mục này).

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI nhận một đường dẫn file làm đầu vào cho thao tác nạp file.
- **FR-002**: Hệ thống PHẢI ghi nhận thông tin cơ bản của file (ít nhất: đường dẫn, tên file, thời điểm nạp) vào nơi lưu trữ bền vững của phiên làm việc trước khi xử lý nội dung.
- **FR-003**: Hệ thống PHẢI tự động chọn đúng bộ đọc nội dung dựa theo đuôi file (Excel cho `.xlsx`/`.csv`, Word cho `.docx`, PDF cho `.pdf`), không phân biệt chữ hoa/thường của đuôi file.
- **FR-004**: Hệ thống PHẢI thông báo cho giao diện thời điểm bắt đầu xử lý nội dung file và thời điểm kết thúc (thành công hoặc lỗi), để giao diện có thể hiển thị trạng thái tiến trình.
- **FR-005**: Khi đuôi file không thuộc danh sách được hỗ trợ, hệ thống PHẢI từ chối xử lý nội dung và trả về lỗi rõ ràng, không được làm hệ thống treo hoặc crash.
- **FR-006**: Các tín hiệu thông báo tiến trình PHẢI dùng một bộ tên/ mã thống nhất, định nghĩa ở một nơi duy nhất trong hệ thống, không được rải rác nhiều chuỗi ký tự tự do ở nhiều nơi khác nhau.

## Tiêu chí thành công

- **SC-001**: Với mỗi loại file hợp lệ (Excel, Word, PDF, CSV), hệ thống chọn đúng bộ đọc tương ứng trong 100% các lần thử ở bộ kiểm thử.
- **SC-002**: Thông tin file được ghi nhận vào nơi lưu trữ bền vững và có thể tra cứu lại sau khi nạp, không bị mất khi khởi động lại.
- **SC-003**: Với file có đuôi không hỗ trợ, hệ thống trả lỗi rõ ràng thay vì im lặng hoặc treo, trong 100% các lần thử ở bộ kiểm thử.
- **SC-004**: Tín hiệu bắt đầu/kết thúc xử lý được phát ra đúng một lần cho mỗi lần nạp file, theo đúng thứ tự (bắt đầu trước, kết thúc sau).

## Giả định

- Việc hiển thị tiến trình lên giao diện người dùng (kéo-thả, hiển thị danh sách file, overlay) thuộc hạng mục khác (F-06); hạng mục này chỉ đảm bảo tín hiệu được phát ra đúng, chưa cần giao diện tiêu thụ thật.
- "Nơi lưu trữ bền vững" là cơ sở dữ liệu cục bộ sẵn có của ứng dụng (đã dùng cho các tính năng khác trong hệ thống).
- Bộ đọc nội dung cho từng loại file (Excel/Word/PDF) đã có sẵn từ các hạng mục trước đó; hạng mục này chỉ cần điều phối gọi đúng bộ đọc, không viết lại logic đọc file.
- Giới hạn kích thước file, xử lý file rất lớn theo từng phần không thuộc phạm vi hạng mục này.

## Ngoài phạm vi

- Giao diện kéo-thả, hiển thị danh sách file, overlay trạng thái (thuộc F-06).
- Chuyển đổi nội dung đã đọc sang Markdown và cache kết quả (thuộc nhóm D-01…D-04).
- OCR cho PDF dạng ảnh/scan (thuộc F-04).
