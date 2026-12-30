# Đặc tả tính năng: Xác nhận ExtractURL nhận URL giữa câu tiếng Việt

**Mã PBI**: K3-01
**Hạng mục lộ trình**: K3-01
**Ngày tạo**: 2026-12-30
**Trạng thái**: Nháp

## Mô tả tổng quan

Người dùng báo lỗi: hỏi "Bạn có truy cập được trang https://www.w3schools.com/html/ không?" thì AI trả lời như không hề có nội dung trang web được nạp vào ngữ cảnh. Nghi vấn ban đầu là hàm nhận diện URL trong câu (`ExtractURL`) không bắt được URL khi nó nằm giữa câu tiếng Việt, đặc biệt khi câu kết thúc bằng dấu `?` ngay sau URL. Hạng mục này xác nhận lại hành vi thật của `ExtractURL` bằng test, bổ sung test case còn thiếu, và chốt rõ ràng (bằng bằng chứng test, không phải suy đoán) liệu nguyên nhân lỗi người dùng gặp có nằm ở bước nhận diện URL hay không — làm cơ sở để các hạng mục `K3-02`/`K3-03` tiếp tục điều tra đúng chỗ.

## Kịch bản & luồng người dùng

### Luồng chính

1. Người dùng gõ câu hỏi có chứa một URL `http(s)://` ở giữa câu tiếng Việt (có dấu, có thể kèm dấu câu ngay sau URL).
2. Hệ thống phải nhận diện đúng URL đó (không lẫn dấu câu thừa ở đầu/cuối) để tiếp tục bước tải nội dung trang.
3. Nếu hành vi hiện tại đã đúng, hạng mục này xác nhận bằng test và không thay đổi logic `ExtractURL`.
4. Nếu phát hiện trường hợp biên thực sự sai (không bắt được URL, hoặc bắt dính dấu câu thừa), sửa `ExtractURL` để xử lý đúng, có test tái hiện lỗi trước khi sửa.

### Kịch bản chấp nhận

1. **Given** câu hỏi `"Bạn có truy cập được trang https://www.w3schools.com/html/ không?"`, **When** gọi `ExtractURL`, **Then** trả về `("https://www.w3schools.com/html/", true)` — không dính ký tự thừa, không mất phần cuối URL.
2. **Given** câu hỏi có URL kết thúc bằng dấu chấm câu cuối câu (`.`) — ví dụ `"Xem tại https://example.com/a."`, **When** gọi `ExtractURL`, **Then** trả về đúng URL không kèm dấu `.` cuối.
3. **Given** câu hỏi có chứa một địa chỉ email (không phải URL `http(s)://`) lẫn trong câu, **When** gọi `ExtractURL`, **Then** không nhận nhầm email là URL (`ok=false` nếu không có URL `http(s)://` nào khác trong câu).
4. **Given** câu hỏi chỉ có đúng 1 URL đơn, không kèm văn bản khác (trường hợp đã có từ `K-01`), **When** gọi `ExtractURL`, **Then** vẫn hoạt động đúng như trước (không hồi quy).

### Trường hợp biên

- URL nằm trong ngoặc đơn/kép ngay trong câu: `(https://example.com/a)` — không được dính dấu `)` vào cuối URL.
- URL có query string chứa ký tự đặc biệt (`?`, `&`) rồi mới tới dấu `?` kết câu tiếng Việt — không được cắt nhầm phần query string hợp lệ thành dấu kết câu.
- Nhiều URL trong cùng một câu — chỉ cần xử lý đúng URL đầu tiên theo hợp đồng hiện có của `K-01` (không mở rộng sang multi-URL, ngoài phạm vi).

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI nhận diện đúng URL `http(s)://` hợp lệ khi URL nằm giữa câu tiếng Việt có dấu, kể cả khi theo sau ngay là dấu `?` kết câu.
- **FR-002**: Hệ thống PHẢI loại bỏ dấu câu bao quanh (`.`, `,`, `;`, `:`, `!`, `?`, `)`, `]`, `}`, `'`, `"`) dính ở cuối URL do nằm trong câu văn, không làm mất ký tự hợp lệ thuộc về URL (ví dụ dấu `/` cuối path, tham số query).
- **FR-003**: Hệ thống KHÔNG được nhận diện địa chỉ email thuần (không có scheme `http(s)://`) là URL.
- **FR-004**: Mọi test hiện có của `K-01` (`detect_test.go`) PHẢI tiếp tục pass sau khi bổ sung test case mới — không có thay đổi hành vi với các case đã xác lập trước đó.
- **FR-005**: Nếu quá trình xác nhận phát hiện `ExtractURL` sai ở một trường hợp biên cụ thể, hệ thống PHẢI được sửa để xử lý đúng trường hợp đó, kèm test tái hiện lỗi trước khi sửa (red-green).

## Tiêu chí thành công

- **SC-001**: Chạy `go test ./internal/webcrawl/...` toàn bộ pass, bao gồm các test case mới cho câu hỏi tiếng Việt chứa URL giữa câu.
- **SC-002**: Có bằng chứng test (test case + kết quả chạy) xác nhận rõ ràng: với đúng câu hỏi người dùng đã báo lỗi, `ExtractURL` trả về `ok=true` và URL chính xác — loại trừ nguyên nhân "không nhận diện được URL" khỏi danh sách nghi vấn cho lỗi crawl w3schools, hoặc nếu phát hiện sai thì đã sửa và có test chứng minh đã hết sai.
- **SC-003**: Không có hồi quy — toàn bộ test cũ của làn `K` liên quan tới `detect.go` vẫn pass.

## Giả định

- Phạm vi hạng mục này chỉ dừng ở bước nhận diện URL trong văn bản câu hỏi (`internal/webcrawl/detect.go`), không điều tra/sửa bước fetch/extract nội dung trang hay đường xử lý lỗi trong `SendMessage` — các phần đó thuộc `K3-02`/`K3-03`.
- Dựa trên việc đọc mã nguồn hiện tại, `ExtractURL` có khả năng đã xử lý đúng case chính được báo lỗi (dùng `regexp` `https?://[^\s<>"']+` rồi `trimTrailing` loại dấu câu cuối) — hạng mục này thiên về **xác nhận bằng test** hơn là **sửa lỗi**, nhưng vẫn giữ FR-005 phòng trường hợp phát hiện case biên thực sự sai khi viết test.

## Ngoài phạm vi

- Điều tra/sửa lý do thật sự khiến model trả lời "không truy cập được trang" (liên quan tới fetch/extract hoặc đường xử lý lỗi của `SendMessage`) — thuộc `K3-02`, `K3-03`.
- Sửa lỗi hiển thị JSON thô trong bong bóng chat — thuộc `K3-04`.
- Thay đổi hợp đồng `ExtractURL` để hỗ trợ nhận diện nhiều URL trong cùng một câu.
