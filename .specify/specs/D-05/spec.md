# Đặc tả tính năng: Hiển thị & xuất Markdown file trong chat

**Mã PBI**: D-05
**Hạng mục lộ trình**: D-05
**Ngày tạo**: 2026-12-28
**Trạng thái**: Nháp

## Mô tả tổng quan

Khi người dùng hỏi xem nội dung một file đã nạp dưới dạng Markdown, màn Hỏi đáp hiển
thị một khối trả lời "Đây là nội dung đã chuyển đổi sang Markdown" chứa đúng nội dung
thật lấy từ `GetOrConvert` (D-04) của file đó, kèm nút "Tải file .md" để xuất nội dung
ra một file `.md` trên máy người dùng.

## Kịch bản & luồng người dùng

### Luồng chính

1. Người dùng đã nạp ít nhất một file (F-06) vào phiên hỏi đáp.
2. Người dùng gõ câu hỏi dạng "xem nội dung file này dạng markdown"/"cho tôi xem dưới
   dạng markdown"/tương tự.
3. Ứng dụng lấy markdown thật của file gần nhất đã nạp xong qua `GetOrConvert`, hiển
   thị khối trả lời chứa nội dung đó kèm nút "Tải file .md".
4. Người dùng bấm "Tải file .md" → hộp thoại lưu file hệ điều hành mở ra, chọn nơi lưu
   → file `.md` được ghi ra đĩa với đúng nội dung đã hiển thị.

### Kịch bản chấp nhận

1. Đã nạp xong 1 file → hỏi "xem nội dung file dạng markdown" → khối trả lời hiện
   đúng nội dung markdown thật của file đó (không phải dữ liệu mẫu).
2. Bấm "Tải file .md" trên khối trả lời → chọn nơi lưu → file `.md` xuất hiện trên đĩa
   với đúng nội dung đã hiển thị trong chat.
3. Chưa nạp file nào mà hỏi câu dạng trên → hiển thị thông báo rõ ràng rằng chưa có
   file nào để xem, không gọi `GetOrConvert` với file không tồn tại.

### Trường hợp biên

- Có nhiều file đã nạp → dùng file nạp xong (`status === 'done'`) gần nhất tính đến
  thời điểm hỏi.
- File đang trong trạng thái "đang xử lý" (chưa xong) → coi như chưa có file sẵn sàng,
  xử lý như trường hợp "chưa có file" ở kịch bản chấp nhận 3.
- `GetOrConvert` báo lỗi (file bị xoá khỏi đĩa, convert lỗi...) → hiển thị lỗi ngắn gọn
  trong khối trả lời, không có nút "Tải file .md".
- Người dùng bấm "Tải file .md" nhưng huỷ hộp thoại lưu → không báo lỗi, không ghi file.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI nhận diện câu hỏi của người dùng có ý định xem nội dung
  file dạng markdown (theo một số mẫu câu tiếng Việt thông dụng) mà không cần gọi LLM.
- **FR-002**: Khi nhận diện đúng ý định và có file đã nạp xong, hệ thống PHẢI gọi
  `GetOrConvert` với file đó và hiển thị đúng nội dung markdown trả về trong khối trả
  lời dạng "Đây là nội dung đã chuyển đổi sang Markdown".
- **FR-003**: Khối trả lời PHẢI có nút "Tải file .md" cho phép xuất đúng nội dung
  markdown đang hiển thị ra một file `.md` trên đĩa qua hộp thoại lưu file của hệ điều
  hành.
- **FR-004**: Khi chưa có file nào nạp xong, hệ thống PHẢI phản hồi thông báo không có
  file để xem thay vì gọi `GetOrConvert`.
- **FR-005**: Khi `GetOrConvert` báo lỗi, hệ thống PHẢI hiển thị lỗi đó trong khối trả
  lời và không hiện nút "Tải file .md".

## Tiêu chí thành công

- **SC-001**: Hỏi "xem nội dung file dạng markdown" với file đã nạp xong → khối trả
  lời hiện đúng nội dung thật của file đó trong vòng chưa đầy 1 giây (đã có cache D-04).
- **SC-002**: Bấm "Tải file .md" lưu được đúng một file `.md` ra máy với nội dung khớp
  100% nội dung hiển thị trong chat.

## Giả định

- Câu hỏi về markdown được nhận diện ở phía giao diện bằng so khớp từ khoá đơn giản
  (ví dụ chứa "markdown" hoặc "định dạng md"/"dạng md"), không cần phân loại ý định
  bằng LLM — đủ cho tiêu chí xong của hạng mục này; phân loại ý định tổng quát hơn
  (nếu cần) thuộc hạng mục khác.
- "File gần nhất" lấy theo file cuối cùng ở trạng thái `done` trong danh sách "File
  trong phiên này" (F-06), đúng với luồng người dùng vừa nạp 1 file rồi hỏi ngay.
- Khối trả lời markdown là tin nhắn chỉ hiển thị phía giao diện (không gọi `SendMessage`
  /không ghi vào bảng `messages`), vì nội dung là dữ liệu file thật chứ không phải câu
  trả lời của LLM; lưu lịch sử loại tin nhắn này (nếu cần) thuộc hạng mục khác.
- Việc ghi file `.md` ra đĩa cần một lệnh IPC nhỏ phía core mở hộp thoại lưu file của hệ
  điều hành (`runtime.SaveFileDialog` của Wails) và ghi nội dung — đây là phần việc tối
  thiểu bắt buộc phải có ở core để nút "Tải file .md" hoạt động thật trên đĩa, không mở
  rộng phạm vi nghiệp vụ backend nào khác.

## Ngoài phạm vi

- Phân loại ý định người dùng tổng quát bằng LLM (nhận diện câu hỏi phức tạp, nhiều
  cách diễn đạt khác).
- Lưu khối trả lời markdown vào lịch sử hội thoại (bảng `messages`)/khôi phục lại khi mở
  lại phiên cũ.
- Cho người dùng chọn đích danh file muốn xem khi có nhiều file (ngoài quy ước "file
  gần nhất").
