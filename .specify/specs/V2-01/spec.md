# Đặc tả tính năng: Content message có cấu trúc (thiết kế + đọc định dạng cũ)

**Mã PBI**: V2-01
**Hạng mục lộ trình**: V2-01
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

Nội dung một tin nhắn trả lời của AI hiện được lưu dưới dạng 1 chuỗi text, đôi khi có chèn thêm 1 chỉ báo đặc biệt ở cuối để đánh dấu "đây là file kết quả" (V-06). Hạng mục này định nghĩa cách lưu nội dung đó thành một danh sách các phần rõ ràng (đoạn text thường, hoặc file kết quả) thay vì phải đoán qua chỉ báo trong text — và đảm bảo đọc lại được cả những tin nhắn cũ đã lưu theo cách trước đây, không làm hỏng lịch sử hội thoại đã có.

## Kịch bản & luồng người dùng

### Luồng chính

Hệ thống đọc một tin nhắn đã lưu (bất kể lưu theo định dạng cũ hay mới) → luôn trả về đúng danh sách các phần nội dung của tin nhắn đó (phần text, phần file nếu có), để các bước sau (hiển thị, gửi lại cho AI...) dùng thống nhất một cách đọc duy nhất.

### Kịch bản chấp nhận

1. Một tin nhắn được lưu đúng theo định dạng mới (danh sách phần có cấu trúc) → đọc lại ra đúng từng phần, đúng loại (text/file), đúng nội dung/tên file.
2. Một tin nhắn cũ chỉ là 1 đoạn text thường (từ trước khi có hạng mục này) → đọc ra đúng 1 phần duy nhất, loại "text", nội dung giữ nguyên.
3. Một tin nhắn cũ có chèn chỉ báo file ở cuối (theo cách làm trước đây, V-06) → đọc ra đúng 2 phần: phần text (nội dung trước chỉ báo) và phần file (tên file đã nhận diện từ chỉ báo).
4. Chuyển một danh sách phần nội dung mới tạo ngược lại thành dạng lưu trữ, rồi đọc lại → phải ra đúng y hệt danh sách ban đầu (không mất/méo dữ liệu qua một vòng lưu rồi đọc lại).

### Trường hợp biên

- Tin nhắn rỗng (chuỗi "") → đọc ra 1 phần text rỗng, không lỗi.
- Dữ liệu lưu trữ bị hỏng/không đúng định dạng nào trong 3 dạng trên → vẫn đọc được, coi toàn bộ là 1 phần text (không làm crash/mất tin nhắn).

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI định nghĩa một cấu trúc nội dung tin nhắn gồm danh sách các phần, mỗi phần có loại (đoạn text thường, hoặc file kết quả), nội dung, và tên file (khi là phần file).
- **FR-002**: Hệ thống PHẢI đọc được tin nhắn đã lưu theo cả 3 dạng: danh sách phần có cấu trúc (mới), text thường không có gì đặc biệt (cũ, trước mọi hạng mục liên quan), text có chỉ báo file ở cuối (cũ, theo cách làm của hạng mục trước — V-06).
- **FR-003**: Hệ thống PHẢI chuyển được một danh sách phần nội dung thành dạng lưu trữ và đọc lại đúng như ban đầu (không mất dữ liệu qua vòng lưu/đọc).
- **FR-004**: Khi dữ liệu lưu trữ không khớp bất kỳ dạng nào ở trên (hỏng/không đọc được), hệ thống PHẢI coi toàn bộ nội dung đó là 1 phần text duy nhất thay vì báo lỗi hay làm mất tin nhắn.

## Tiêu chí thành công

- **SC-001**: Mọi tin nhắn đã lưu từ trước (dù theo cách cũ nào) vẫn đọc được đúng nội dung sau khi áp dụng thay đổi này, không có hội thoại cũ nào bị mất hoặc hiển thị sai.
- **SC-002**: Việc lưu rồi đọc lại một nội dung theo định dạng mới cho kết quả giống hệt 100% so với trước khi lưu.

## Giả định

- Hạng mục này chỉ làm phần "định nghĩa cấu trúc + đọc/ghi đúng" (nền tảng dữ liệu) — việc đổi luồng hỏi AI để nó trả lời theo cấu trúc mới (thay vì chèn chỉ báo) và đổi giao diện hiển thị theo từng phần là hai hạng mục kế tiếp (V2-02, V2-03), không nằm trong phạm vi hạng mục này.
- "Phần file" ở đây tái dùng đúng khái niệm "file kết quả AI tự sinh" đã có từ `V-06`, chỉ đổi cách lưu trữ, không đổi khái niệm nghiệp vụ.

## Ngoài phạm vi

- Đổi cách AI được yêu cầu trả lời (vẫn dùng cơ chế chỉ báo cũ của `V-06` cho tới khi `V2-02` đổi).
- Đổi giao diện hiển thị tin nhắn (vẫn hiển thị như cũ cho tới khi `V2-03` đổi).
- Di trú (migrate) toàn bộ dữ liệu cũ sang định dạng mới ngay lập tức — đọc đúng theo cả 2 định dạng cũ là đủ, không cần chuyển đổi dữ liệu đã lưu.
