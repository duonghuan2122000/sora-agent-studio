# Đặc tả tính năng: Hỏi đáp theo file đã nạp (ngữ cảnh thật + các bước xử lý thật)

**Mã PBI**: A-05
**Hạng mục lộ trình**: A-05
**Ngày tạo**: 2026-12-28
**Trạng thái**: Nháp

## Mô tả tổng quan

Khi người dùng đã nạp một file và đặt câu hỏi trong màn Hỏi đáp, câu trả lời của AI phải dựa trên đúng nội dung file đó (không chỉ chat tự do chung chung). Với file nhỏ, toàn bộ nội dung được đưa thẳng vào ngữ cảnh; với file lớn, hệ thống tự tìm các đoạn liên quan nhất tới câu hỏi trước khi đưa vào ngữ cảnh. Khối "các bước AI đang xử lý" hiển thị đúng các bước thật đang diễn ra thay vì dữ liệu mẫu cố định.

## Kịch bản & luồng người dùng

### Luồng chính

1. Người dùng đã nạp một file trong phiên và đặt câu hỏi liên quan đến file đó.
2. Hệ thống lấy nội dung file (đã chuyển `.md`), xác định file nhỏ hay lớn.
3. Nếu nhỏ: đưa thẳng nội dung vào ngữ cảnh gửi AI.
4. Nếu lớn: tìm các đoạn nội dung liên quan nhất tới câu hỏi, chỉ đưa các đoạn đó vào ngữ cảnh.
5. AI trả lời dựa trên ngữ cảnh file, hiển thị trong khung chat như bình thường.
6. Trong lúc xử lý, khối "các bước AI đang xử lý" hiện đúng tiến trình thật (ví dụ: đọc file → tìm đoạn liên quan → soạn trả lời), từng bước chuyển trạng thái đang làm → đã xong.

### Kịch bản chấp nhận

1. Nạp một file nhỏ, hỏi một câu liên quan đến nội dung file → câu trả lời phản ánh đúng nội dung file (không phải trả lời chung chung); khối bước xử lý hiện 2 bước thật ("Đọc nội dung file", "Soạn câu trả lời").
2. Nạp một file đủ lớn để vượt ngưỡng "nhỏ", hỏi một câu → câu trả lời dựa trên đoạn nội dung liên quan nhất tới câu hỏi; khối bước xử lý hiện 3 bước thật ("Đọc nội dung file", "Tìm đoạn liên quan", "Soạn câu trả lời").
3. Đặt câu hỏi khi không chọn file nào trong phiên → hệ thống chat tự do như hiện tại (không đổi hành vi cũ), không hiện khối bước xử lý.
4. Hỏi lại một câu khác về cùng file lớn đã hỏi trước đó → không phải xử lý lại từ đầu phần tìm đoạn liên quan nếu nội dung file không đổi (tránh tính phí/chờ lặp lại không cần thiết).

### Trường hợp biên

- File đã nạp nhưng rỗng hoặc lỗi convert → báo lỗi rõ ràng, không gửi ngữ cảnh rỗng cho AI.
- Gọi API tìm đoạn liên quan (embedding) thất bại (mạng lỗi, API lỗi) → báo lỗi cho người dùng, không rơi về trả lời không có ngữ cảnh mà không báo.

## Yêu cầu chức năng

- **FR-001**: Người dùng PHẢI chọn được một file đã nạp xong trong phiên làm ngữ cảnh cho câu hỏi tiếp theo trong màn Hỏi đáp.
- **FR-002**: Khi câu hỏi có file làm ngữ cảnh và file đó nhỏ (dưới ngưỡng token quy định), hệ thống PHẢI đưa toàn bộ nội dung file vào ngữ cảnh gửi AI.
- **FR-003**: Khi câu hỏi có file làm ngữ cảnh và file đó lớn (vượt ngưỡng), hệ thống PHẢI tìm và chỉ gửi các đoạn nội dung liên quan nhất tới câu hỏi (không gửi toàn bộ file).
- **FR-004**: Hệ thống PHẢI tránh gửi lẫn nội dung file như một chỉ dẫn (instruction) — nội dung file luôn được đánh dấu rõ là dữ liệu tham khảo.
- **FR-005**: Khối "các bước AI đang xử lý" PHẢI phản ánh đúng các bước thật đang diễn ra cho câu hỏi hiện tại (không còn dữ liệu mẫu cố định), tương ứng với nhánh file nhỏ hay lớn.
- **FR-006**: Khi câu hỏi không chọn file làm ngữ cảnh, hành vi chat tự do hiện có PHẢI giữ nguyên, không hiện khối bước xử lý.
- **FR-007**: Với cùng một file lớn, việc tìm đoạn liên quan cho các câu hỏi sau PHẢI tái sử dụng kết quả đã phân tích trước đó của file (không phân tích lại toàn bộ file mỗi câu hỏi), trừ khi file đó chưa từng được phân tích.

## Tiêu chí thành công

- **SC-001**: Hỏi một câu về nội dung cụ thể trong file nhỏ đã nạp → câu trả lời chứa thông tin đúng từ file, không phải câu trả lời chung chung.
- **SC-002**: Hỏi một câu về nội dung cụ thể trong file lớn đã nạp → câu trả lời chứa thông tin đúng từ đoạn liên quan trong file.
- **SC-003**: Khối "các bước xử lý" hiện đúng số bước và nhãn bước tương ứng với nhánh file nhỏ/lớn, không còn nhãn/bước giả lập cố định.
- **SC-004**: Không chọn file nào → hành vi hỏi đáp giữ nguyên như trước khi có tính năng này.

## Giả định

- "File nhỏ"/"file lớn" dùng đúng ngưỡng token đã có từ A-01/A-02 (`analysis.IsSmallFile`), không cần ngưỡng riêng.
- Model dùng để tìm đoạn liên quan (embedding) dùng chung kết nối mặc định (làn S) hiện có, không cần cấu hình model embedding riêng ở hạng mục này.
- Chỉ hỗ trợ chọn 1 file làm ngữ cảnh cho mỗi câu hỏi (đúng theo tiêu chí xong của dòng lộ trình A-05), không hỏi nhiều file cùng lúc.
- "Phân tích lại" chủ động theo yêu cầu người dùng (giống nút ở A-06) không thuộc phạm vi hạng mục này — chỉ cần tránh phân tích lại khi không cần.

## Ngoài phạm vi

- Chọn nhiều file cùng lúc làm ngữ cảnh cho một câu hỏi.
- Cấu hình ngưỡng "nhỏ/lớn" hoặc model embedding riêng qua UI cài đặt.
- Nút "phân tích lại" thủ công cho luồng hỏi đáp theo file (khác với A-06 chỉ số nổi bật).
