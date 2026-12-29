# Đặc tả tính năng: Fetcher HTTP crawl trang web (timeout, giới hạn kích thước, chặn SSRF)

**Mã PBI**: K-02
**Hạng mục lộ trình**: K-02
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

Sau khi `K-01` nhận diện được URL trong câu hỏi, cần một bước tải nội dung trang web đó về một cách an toàn: có giới hạn thời gian chờ, giới hạn dung lượng tải về, và quan trọng nhất — không cho phép request tới các địa chỉ mạng nội bộ của chính máy người dùng (vì đây là app desktop chạy trên máy người dùng, URL người dùng dán vào chat không đáng tin).

## Kịch bản & luồng người dùng

### Luồng chính
Hệ thống nhận một URL hợp lệ (từ `K-01`). Hệ thống tải nội dung trang về trong giới hạn thời gian và dung lượng cho phép, trả về nội dung thô (HTML) để bước sau (`K-03`) xử lý.

### Kịch bản chấp nhận
1. URL trỏ tới một trang web công khai phản hồi bình thường → tải về đúng nội dung.
2. URL trỏ tới một địa chỉ mạng nội bộ (loopback, private, link-local) → bị từ chối ngay, không gửi request thật ra mạng.
3. Trang phản hồi vượt quá giới hạn dung lượng cấu hình → dừng tải giữa chừng, báo lỗi rõ ràng, không đọc hết toàn bộ response.
4. Trang không phản hồi trong thời gian giới hạn (timeout) → báo lỗi rõ ràng, không treo ứng dụng.
5. URL dùng scheme khác `http`/`https` (ví dụ `file://`, `ftp://`) → bị từ chối ngay.

### Trường hợp biên
- URL hợp lệ về cú pháp nhưng domain không resolve được (DNS lỗi) → báo lỗi rõ ràng, không crash.
- Redirect (3xx) từ server → cho phép theo dõi redirect, nhưng mỗi địa chỉ đích sau redirect cũng phải được kiểm tra chặn SSRF như địa chỉ gốc.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI chỉ chấp nhận URL scheme `http` hoặc `https`; từ chối ngay các scheme khác.
- **FR-002**: Hệ thống PHẢI resolve DNS của host trong URL và từ chối request nếu địa chỉ IP thuộc dải loopback, private (RFC 1918) hoặc link-local — trước khi gửi request thật.
- **FR-003**: Hệ thống PHẢI giới hạn thời gian chờ phản hồi (timeout cấu hình được); vượt quá thời gian này PHẢI trả lỗi rõ ràng thay vì treo vô thời hạn.
- **FR-004**: Hệ thống PHẢI giới hạn dung lượng tải về (cấu hình được); khi response vượt ngưỡng PHẢI dừng đọc và trả lỗi rõ ràng, không đọc hết dữ liệu còn lại.
- **FR-005**: Khi có lỗi (timeout, DNS, HTTP lỗi, bị chặn SSRF, vượt kích thước), hệ thống PHẢI trả về lỗi có thông tin rõ ràng để các bước sau (và cuối cùng là người dùng) hiểu được nguyên nhân, không panic/crash.
- **FR-006**: Khi server trả redirect, mỗi địa chỉ đích của redirect PHẢI được kiểm tra chặn SSRF giống như địa chỉ gốc trước khi tiếp tục theo dõi.

## Tiêu chí thành công

- **SC-001**: Fetch một trang công khai (mock server local trong môi trường test) trả đúng nội dung.
- **SC-002**: URL trỏ tới loopback/private/link-local IP bị chặn 100% các trường hợp test, không có request thật nào được gửi tới các địa chỉ đó.
- **SC-003**: Response vượt giới hạn kích thước bị dừng đúng lúc, không đọc hết toàn bộ dữ liệu.
- **SC-004**: `go test`/`go vet` qua, không phá test cũ.

## Giả định

- Timeout và giới hạn kích thước là hằng số/biến cấu hình trong code ở bước này (không cần UI cho người dùng chỉnh — đó là phạm vi khác nếu cần sau này).
- Chỉ trả về nội dung thô (HTML dạng `[]byte`/`string`) + metadata tối thiểu (status code); việc trích xuất nội dung chính từ HTML là `K-03`, không thuộc phạm vi này.
- "Chặn SSRF" ở mức resolve-DNS-rồi-kiểm-IP là đủ cho mục tiêu hạn chế rủi ro truy cập mạng nội bộ của làn này; không cần full danh sách allowlist domain do người dùng cấu hình (khác với connector ở làn `P` — đó là tool gọi API định sẵn, còn đây là URL bất kỳ người dùng dán vào chat).

## Ngoài phạm vi

- Trích xuất nội dung chính từ HTML, convert sang Markdown (là `K-03`).
- Cache kết quả crawl (là `K-04`).
- Cấu hình timeout/giới hạn kích thước qua UI.
