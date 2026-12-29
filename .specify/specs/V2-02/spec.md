# Đặc tả tính năng: LLM trả lời theo cấu trúc block thay chỉ báo marker text

**Mã PBI**: V2-02
**Hạng mục lộ trình**: V2-02
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

Thay vì yêu cầu AI chèn 1 dòng chỉ báo đặc biệt vào cuối câu trả lời khi tạo file kết quả (cách làm cũ, `V-06`), giờ AI được yêu cầu trả lời theo một cấu trúc rõ ràng (danh sách các phần, mỗi phần có loại — đoạn text thường hoặc file kết quả) khi nó cố ý tạo ra nội dung dạng file. Hệ thống đọc đúng cấu trúc đó (dùng cơ chế đọc đã xây ở hạng mục trước — `V2-01`), lưu lại theo đúng cấu trúc, và vẫn cung cấp đủ thông tin để các phần khác của hệ thống (hiện tại là giao diện) tiếp tục hoạt động như trước.

## Kịch bản & luồng người dùng

### Luồng chính

Người dùng hỏi, yêu cầu AI tạo 1 file kết quả, diễn đạt theo cách nào cũng được (không bắt buộc chứa từ "markdown"/".md") → AI trả lời theo cấu trúc có phần file rõ ràng → hệ thống nhận diện đúng, lưu lại, và câu trả lời hiển thị cho người dùng vẫn đúng như trước (chip file + nội dung xem được), không có gì đổi ở giao diện trong hạng mục này.

### Kịch bản chấp nhận

1. Câu hỏi yêu cầu tạo file, AI trả lời đúng theo cấu trúc mới (có phần file) → hệ thống nhận diện đúng tên file, nội dung hiển thị cho người dùng không lẫn bất kỳ cú pháp kỹ thuật nào của cấu trúc đó.
2. Câu hỏi bình thường (không yêu cầu file), AI trả lời bằng text tự nhiên như mọi khi → hệ thống xử lý bình thường, không coi đó là file kết quả.
3. AI trả lời sai cấu trúc đã yêu cầu (ví dụ lỗi định dạng) khi đáng lẽ phải tạo file → hệ thống không báo lỗi/không mất câu trả lời — coi toàn bộ nội dung là 1 đoạn text thường, hiển thị bình thường cho người dùng.
4. Một hội thoại cũ đã lưu theo cách làm trước đây (`V-06`, chỉ báo marker text) vẫn mở lại và hiển thị đúng như trước — không có hội thoại cũ nào bị vỡ sau thay đổi này.

### Trường hợp biên

- AI trả lời không theo cấu trúc mới dù câu hỏi rõ ràng yêu cầu tạo file (model không tuân theo hướng dẫn) → không có cơ chế thử lại/sửa chữa tự động trong phạm vi hạng mục này, coi như trả lời thường.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI hướng dẫn AI luôn trả lời theo cấu trúc danh sách phần (đoạn text thường / file kết quả) cho mọi câu trả lời — kể cả câu trả lời bình thường (chỉ gồm 1 phần text) — thay vì chỉ dùng cấu trúc này riêng cho trường hợp tạo file, và thay vì chèn chỉ báo vào cuối text như trước.
- **FR-002**: Hệ thống PHẢI đọc đúng câu trả lời của AI theo cấu trúc đó (tái dùng cơ chế đọc đã có từ hạng mục trước, đọc được cả cách cũ để không vỡ hội thoại cũ).
- **FR-003**: Khi AI trả lời không đúng cấu trúc đã yêu cầu, hệ thống PHẢI coi toàn bộ nội dung là 1 đoạn text thường, không báo lỗi, không mất nội dung.
- **FR-004**: Kết quả trả về cho giao diện PHẢI vẫn chứa đủ thông tin để giao diện tiếp tục hoạt động không đổi so với trước (nội dung hiển thị không lẫn cú pháp kỹ thuật, vẫn biết được có file kết quả hay không và tên file).
- **FR-005**: Nội dung lưu lại cho hội thoại PHẢI theo đúng cấu trúc mới (để lần mở lại sau không cần đoán qua chỉ báo text nữa).

## Tiêu chí thành công

- **SC-001**: Hỏi AI tạo file kết quả theo nhiều cách diễn đạt khác nhau (không cần chứa đúng từ khoá cụ thể) → hệ thống nhận diện đúng file kết quả trong mọi trường hợp AI tuân theo hướng dẫn.
- **SC-002**: Câu trả lời bình thường (không yêu cầu file) không bao giờ bị nhận nhầm thành file kết quả.
- **SC-003**: Hội thoại cũ (lưu theo cách làm trước thay đổi này) vẫn mở lại đúng 100%, không có trường hợp hỏng dữ liệu.

## Giả định

- Giao diện hiển thị chưa đổi trong hạng mục này (sẽ đổi ở hạng mục kế tiếp, `V2-03`) — kết quả trả về cho giao diện vẫn phải tương thích với cách đọc hiện tại của giao diện.
- "File kết quả" vẫn là khái niệm đã có từ `V-06` (file `.md` do AI tự sinh để tải về), chỉ đổi cách AI báo hiệu và cách hệ thống lưu trữ.

## Ngoài phạm vi

- Đổi giao diện hiển thị theo từng phần nội dung (thuộc `V2-03`).
- Cơ chế thử lại/tự sửa khi AI trả lời sai cấu trúc.
- Di trú dữ liệu cũ sang cấu trúc mới (đọc đúng cả 2 cách là đủ, không cần chuyển đổi hàng loạt).
