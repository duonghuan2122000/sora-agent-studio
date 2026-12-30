# Tasks: K3-03 — Xác nhận lỗi crawl được báo rõ ràng, không bị im lặng

- [X] T001 Chạy lại `go test . -run TestSendMessageWithURL -v` (trong `app/core`) — xác nhận `TestSendMessageWithURL_CrawlLoi_TraLoiRoRang` vẫn pass, ghi log vào `.specify/specs/K3-03/evidence/`
- [X] T002 Thêm test mới `TestSendMessageWithURLLoiVaFile_KhongAmThamBoQua` trong `app/core/app_test.go`: câu hỏi có cả URL lỗi (mock `crawlURL` trả lỗi) và `fileID` hợp lệ → kỳ vọng `SendMessage` trả lỗi, KHÔNG gọi model (handler test `t.Fatal` nếu bị gọi), không lưu message assistant
- [X] T003 Chạy `go test . -v -run TestSendMessage` trong `app/core`, xác nhận test mới (T002) pass và toàn bộ test `K-05` cũ vẫn pass — không hồi quy
- [X] T004 [P] Đọc `app/ui/src/composables/useChat.ts` + `app/ui/src/views/HoiDapView.vue`, xác nhận bằng trích dẫn cụ thể (số dòng) rằng `chatError` (nội dung lỗi thật) được truyền vào `sora-chat-error-card`, không phải message mặc định — ghi vào `.specify/specs/K3-03/evidence/xac-nhan-fe.md`
- [X] T005 [P] Thêm test `useChat.spec.ts`: mô phỏng `SendMessage` reject với message giống lỗi crawl thật (vd `'lấy nội dung trang "https://example.com" thất bại: tải trang thất bại: timeout'`) → kỳ vọng `error.value` đúng bằng message đó, `errorKind.value` hợp lệ (`'unknown'` theo `classifyChatError` hiện tại)
- [X] T006 Chạy `npx vitest run useChat.spec.ts` (trong `app/ui`), xác nhận test mới (T005) pass và toàn bộ test `useChat` cũ vẫn pass
- [X] T007 Chạy toàn bộ `go test ./...` (trong `app/core`) để xác nhận không hồi quy ở package khác, lưu tóm tắt vào `.specify/specs/K3-03/evidence/full-test-output.txt`
- [X] T008 Viết kết luận vào `.specify/specs/K3-03/evidence/ket-luan.md`: xác nhận giả thuyết "lỗi crawl bị nuốt im lặng" đã sai (đóng cùng root cause với K3-02), đường lỗi `K-05`+`X-02` đã hoạt động đúng từ trước; khuyến nghị xem xét đóng sớm `K3-05` (vì FE đã hiển thị đúng) khi làm tới
- [X] T009 Gộp bằng chứng vào `.specify/specs/K3-03/evidence/testcases.md` theo đúng định dạng chuẩn (mỗi task kiểm thử 1 mục: input/expected/actual/pass-fail) + log tổng kết
