# Kết luận K3-01

`ExtractURL` (`app/core/internal/webcrawl/detect.go`) nhận diện **đúng** URL trong câu hỏi
người dùng đã báo lỗi — không cần sửa code.

- Test `TestExtractURL_CauHoiNguoiDungBaoLoi` dùng nguyên văn câu `"Bạn có truy cập được
  trang https://www.w3schools.com/html/ không?"` → `ExtractURL` trả về
  `("https://www.w3schools.com/html/", true)`, chính xác.
- Các trường hợp biên khác (query string trước dấu `?` kết câu, dấu câu cuối câu, URL trong
  ngoặc, email không bị nhận nhầm) đều pass, kể cả các case đã có từ trước (`K-01`).
- Toàn bộ `go test ./...` của `app/core` pass — không hồi quy.

**Kết luận**: nguyên nhân lỗi "AI trả lời như không crawl được trang" **không nằm ở bước
nhận diện URL**. Hướng điều tra tiếp theo (K3-02/K3-03) nên tập trung vào:

1. Bước fetch/extract nội dung thật của `w3schools.com/html/` (`K3-02`) — khả năng bị chặn
   bot, hoặc `ExtractMarkdown`/ngưỡng `K-08` loại nội dung do trang có nhiều sidebar/nav.
2. Đường xử lý lỗi của `buildURLContextMessages`/`SendMessage` (`K3-03`) — nếu crawl lỗi mà
   lỗi đó không được trả về rõ ràng cho người dùng, luồng có thể vẫn gọi LLM mà không có
   context trang web, khiến model tự trả lời theo kiểu "không có khả năng truy cập internet".
