# Đặc tả tính năng: Cache nội dung đã crawl theo URL (TTL)

**Mã PBI**: K-04
**Hạng mục lộ trình**: K-04
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

`K-02`/`K-03` đã có thể tải và trích nội dung Markdown từ một URL, nhưng mỗi lần hỏi lại cùng một trang sẽ crawl lại từ đầu — tốn thời gian và băng thông, giống vấn đề mà `D-04` đã giải quyết cho file (cache convert). Cần cache nội dung đã crawl theo URL, có hạn dùng (TTL) để dữ liệu không quá cũ khi trang web đã đổi nội dung.

## Kịch bản & luồng người dùng

### Luồng chính
Hệ thống nhận một URL cần lấy nội dung. Nếu đã có cache còn trong hạn dùng, trả ngay nội dung cache, không crawl lại. Nếu chưa có cache hoặc cache đã hết hạn, crawl mới (gọi `K-02`+`K-03`), lưu lại cache, rồi trả về.

### Kịch bản chấp nhận
1. Lần đầu hỏi về một URL → crawl mới, lưu cache, trả đúng nội dung.
2. Hỏi lại cùng URL đó ngay sau, còn trong hạn dùng → trả từ cache, không crawl lại lần nữa (không gọi fetcher thêm lần nào).
3. Hỏi lại cùng URL sau khi cache đã hết hạn → crawl lại (không dùng cache cũ), cập nhật cache với nội dung mới.

### Trường hợp biên
- Crawl lần đầu bị lỗi (trang không tải được) → không lưu cache gì cả, lỗi trả về cho người gọi.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI lưu lại nội dung đã crawl thành công (tiêu đề + Markdown) theo URL, kèm thời điểm crawl.
- **FR-002**: Khi được hỏi về một URL đã có cache còn trong hạn dùng (TTL cấu hình được), hệ thống PHẢI trả thẳng từ cache, không crawl lại.
- **FR-003**: Khi chưa có cache hoặc cache đã hết hạn, hệ thống PHẢI crawl mới và cập nhật lại cache với kết quả mới.
- **FR-004**: Khi crawl thất bại, hệ thống PHẢI không ghi/đổi cache, trả lỗi cho người gọi.

## Tiêu chí thành công

- **SC-001**: Crawl lần đầu ghi đúng cache; gọi lại trong TTL đọc cache, không crawl lại (đếm số lần gọi fetcher = 1 sau 2 lần gọi hàm).
- **SC-002**: Gọi lại sau khi hết TTL → crawl lại (đếm số lần gọi fetcher = 2).
- **SC-003**: `go test`/`go vet` qua, không phá test cũ.

## Giả định

- TTL là tham số truyền vào hàm (không cần UI cấu hình ở hạng mục này) — mỗi lần gọi có thể truyền TTL khác nhau nếu cần sau này.
- Tái dùng đúng pattern của `D-04`/`internal/files.Repository.GetOrConvert`: hàm nhận một callback crawl, tự tra cache trước, gọi callback nếu cần, rồi tự lưu cache.
- Bảng mới `web_pages` độc lập với `files`/`file_conversions` (nguồn dữ liệu khác — URL thay vì file nội bộ).

## Ngoài phạm vi

- Dọn cache cũ/giới hạn số lượng bản ghi (chưa cần ở hạng mục này).
- Ghép vào luồng `SendMessage` thật (là `K-05`).
