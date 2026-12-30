# Kế hoạch triển khai: K3-03 — Xác nhận lỗi crawl được báo rõ ràng, không bị im lặng

File liên quan (đọc để xác nhận, dự kiến KHÔNG sửa):
- `app/core/app.go` — `buildURLContextMessages`/`SendMessage` (K-05): đã bọc lỗi crawl, trả lỗi ngay, không gọi LLM.
- `app/core/app_test.go` — `TestSendMessageWithURL_CrawlLoi_TraLoiRoRang` (đã có) chạy lại lấy bằng chứng mới.
- `app/ui/src/composables/useChat.ts` — cơ chế lỗi chung `X-02` (`error`/`errorKind`/`classifyChatError`), áp dụng cho mọi lỗi `SendMessage` kể cả crawl.
- `app/ui/src/views/HoiDapView.vue` — `sora-chat-error-card` nhận `:message="chatError"` (nội dung lỗi thật, không phải default).

Quyết định kỹ thuật chính:
- Đây là hạng mục **xác nhận**, không phải sửa lỗi — dựa trên phát hiện của `K3-02` (crawl không hề lỗi trong bug gốc) và đọc lại mã nguồn `K-05`/`X-02` cho thấy đường lỗi đã đúng từ trước.
- Chạy lại test BE đã có (`TestSendMessageWithURL_CrawlLoi_TraLoiRoRang`, `TestSendMessageWithURLVaFile_CaHaiNguonThamKhao`) làm bằng chứng, không viết lại.
- Thêm 1 test BE mới tái hiện đúng trường hợp biên nêu ở spec (URL lỗi + có file đính kèm cùng lúc) nếu chưa có coverage chính xác — kiểm tra trước khi viết để tránh trùng.
- Thêm 1 test FE (`useChat.spec.ts`) đặt tên rõ theo ngữ cảnh "lỗi crawl" (dùng message mẫu giống lỗi crawl thật) để tài liệu hoá rằng cơ chế lỗi chung cũng phủ đúng trường hợp này — dù cơ chế đã tổng quát, test cụ thể giúp tránh hồi quy im lặng sau này.
- Không sửa `sora-chat-error-card.vue`/tiêu đề thẻ lỗi — ngoài phạm vi theo giả định trong spec.

Rủi ro/điểm cần lưu ý:
- Nếu khi rà lại phát hiện trường hợp biên thực sự bị bỏ sót (ví dụ URL+file, lỗi URL không chặn), phải sửa code thật (FR-004), không chỉ viết test xác nhận suông.
