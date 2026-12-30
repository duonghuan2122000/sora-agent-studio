# Đặc tả tính năng: Xác nhận lỗi crawl được báo rõ ràng cho người dùng, không bị im lặng

**Mã PBI**: K3-03
**Hạng mục lộ trình**: K3-03
**Ngày tạo**: 2026-12-30
**Trạng thái**: Nháp

## Mô tả tổng quan

Lane `K3` được lập ra sau bug report "AI báo không truy cập được trang web" (w3schools.com), với giả thuyết ban đầu là `SendMessage`/`buildURLContextMessages` (K-05) có thể đang để lỗi crawl "lọt qua" một cách im lặng — tức model vẫn được gọi bình thường dù crawl thất bại, khiến model tự bịa câu trả lời như không có internet.

`K3-02` đã tìm ra root cause thật của bug: **crawl không hề lỗi** — fetch thành công, vượt ngưỡng `K-08`, nhưng thuật toán chọn sai vùng nội dung (đã sửa). Vậy giả thuyết "lỗi bị nuốt im lặng" có còn đúng cho trường hợp crawl **thực sự** thất bại (timeout, SSRF-block, HTTP lỗi, `K-08`) hay không? Hạng mục này xác nhận lại bằng cách đọc mã nguồn + chạy test thật (cả BE lẫn FE), không giả định.

Qua rà soát: `buildURLContextMessages` (`app.go`) đã bọc lỗi crawl bằng `fmt.Errorf("lấy nội dung trang %q thất bại: %w", url, err)` và trả lên `SendMessage`, khiến `SendMessage` trả lỗi ngay, **không gọi LLM** — đã có test `TestSendMessageWithURL_CrawlLoi_TraLoiRoRang` xác nhận hành vi này từ trước (viết lúc làm `K-05`). Phía FE, `useChat.ts` (cơ chế lỗi chung `X-02`) bắt lỗi IPC trong `catch`, gán vào `error`/`errorKind`, và `HoiDapView.vue` hiện `sora-chat-error-card` với `:message="chatError"` (nội dung lỗi thật, không phải message mặc định chung chung) — nghĩa là lỗi crawl thật sự **đã được** hiển thị rõ ràng cho người dùng từ trước, qua đúng cơ chế lỗi chung của toàn app, không bị im lặng.

## Kịch bản & luồng người dùng

### Luồng chính

1. Người dùng hỏi về một URL mà việc tải/trích nội dung thất bại thật sự (timeout, chặn SSRF, HTTP lỗi, hoặc nội dung quá ngắn theo `K-08`).
2. Hệ thống KHÔNG được gọi LLM với ngữ cảnh rỗng/thiếu — phải dừng lại và trả lỗi rõ ràng.
3. Người dùng nhìn thấy thông báo lỗi cụ thể trong khung chat (không phải một câu trả lời bình thường của AI đánh lừa rằng "không có internet"), có thể bấm thử lại.

### Kịch bản chấp nhận

1. **Given** `crawlURL` trả lỗi (giả lập timeout), **When** gọi `SendMessage` với câu hỏi chứa URL đó, **Then** `SendMessage` trả `err != nil`, không gọi model, không lưu message assistant nào (chỉ còn message user) — đã có test `TestSendMessageWithURL_CrawlLoi_TraLoiRoRang` xác nhận, hạng mục này chạy lại để lấy bằng chứng mới nhất.
2. **Given** `SendMessage` (qua IPC) ném lỗi bất kỳ (bao gồm lỗi crawl), **When** FE gọi qua `useChat.doSend`, **Then** `error`/`errorKind` được gán đúng nội dung lỗi thật, không phải message mặc định — đã có test chung `X-02` (`phân loại lỗi không xác định khi message không khớp mẫu lỗi mạng`) xác nhận cơ chế này hoạt động đúng với message bất kỳ.
3. **Given** toàn bộ luồng trên, **When** so khớp với tiêu chí "không bị im lặng" của `K3`, **Then** kết luận rõ ràng: hành vi đã đúng từ trước (`K-05`+`X-02`), không phát hiện lỗi mới cần sửa ở BE/FE cho trường hợp crawl lỗi thật.

### Trường hợp biên

- Lỗi `K-08` (nội dung quá ngắn, trang SPA) — cũng đi qua đúng đường lỗi của `crawlURL`/`buildURLContextMessages` như mọi lỗi crawl khác, không có nhánh xử lý riêng biệt nào bị bỏ sót.
- Câu hỏi có cả URL và file đính kèm, URL lỗi — phải vẫn dừng lại báo lỗi (không âm thầm bỏ qua phần URL rồi trả lời chỉ dựa vào file).

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI tiếp tục đảm bảo (xác nhận bằng test, không chỉ đọc code): khi `crawlURL` trả lỗi, `SendMessage` trả lỗi ngay, không gọi LLM, không lưu message assistant.
- **FR-002**: Hệ thống PHẢI tiếp tục đảm bảo: khi câu hỏi có cả URL lỗi và file đính kèm, lỗi crawl vẫn chặn toàn bộ `SendMessage`, không âm thầm bỏ qua URL để trả lời chỉ dựa vào file.
- **FR-003**: Phía FE PHẢI tiếp tục hiển thị đúng nội dung lỗi thật (không phải message mặc định chung chung) khi `SendMessage` lỗi do crawl — xác nhận lại bằng cách đọc `HoiDapView.vue`/`useChat.ts`, không cần viết lại cơ chế đã có.
- **FR-004**: Nếu trong quá trình xác nhận phát hiện một trường hợp biên cụ thể thực sự bị bỏ sót (lỗi vẫn lọt qua im lặng), hệ thống PHẢI được sửa và có test tái hiện lỗi trước khi sửa (red-green).

## Tiêu chí thành công

- **SC-001**: Chạy lại `TestSendMessageWithURL_CrawlLoi_TraLoiRoRang` (và test liên quan URL+file) — pass, xác nhận lỗi crawl không bị im lặng.
- **SC-002**: Có bằng chứng (test case + trích dẫn mã nguồn FE) xác nhận rõ ràng: nội dung lỗi thật được hiển thị cho người dùng qua `sora-chat-error-card`, không phải message mặc định — loại trừ giả thuyết "lỗi crawl bị nuốt im lặng" khỏi danh sách nguyên nhân còn nghi vấn của lane `K3`.
- **SC-003**: Không có hồi quy — toàn bộ test cũ liên quan (`K-05`, `X-02`) vẫn pass.

## Giả định

- Dựa trên đọc mã nguồn hiện tại, giả thuyết ban đầu của lane `K3` ("đường lỗi bị nuốt im lặng") **nhiều khả năng đã sai** — nguyên nhân thật của bug người dùng gặp đã được `K3-02` xử lý xong (crawl không lỗi, chỉ chọn sai nội dung). Hạng mục này thiên về **xác nhận bằng test** hơn là **sửa lỗi**, nhưng vẫn giữ FR-004 phòng trường hợp phát hiện case biên thực sự bị bỏ sót khi rà lại.
- Không mở rộng phạm vi sang cải thiện nội dung/văn phong thông báo lỗi (ví dụ tiêu đề thẻ lỗi "Đã xảy ra lỗi không xác định" khá chung chung dù message chi tiết bên dưới đã đúng) — nằm ngoài phạm vi hạng mục này trừ khi phát hiện đây thực sự là lý do người dùng không hiểu được lỗi.

## Ngoài phạm vi

- Thiết kế lại UI/UX thẻ lỗi (tiêu đề, icon theo loại lỗi cụ thể hơn "network"/"unknown") — có thể là cải tiến riêng, không thuộc `K3-03`.
- Sửa lỗi hiển thị JSON thô trong bong bóng chat — thuộc `K3-04`.
- Hạng mục `K3-05` (nếu phát hiện FE đã hiển thị đúng, báo lại cho người dùng để cân nhắc đóng `K3-05` sớm thay vì làm trùng việc).
