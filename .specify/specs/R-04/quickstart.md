# Quickstart kiểm thử: R-04 Streaming câu trả lời AI

1. Chạy `xvfb-run wails dev` (môi trường cloud Linux) tại `app/`.
2. Mở màn hình Hỏi đáp, chọn một kết nối model mặc định đã cấu hình (làn S).
3. Gõ một câu hỏi bất kỳ và gửi.
4. Quan sát: nội dung câu trả lời của AI xuất hiện dần theo từng đoạn trong bong bóng chat, không phải hiện trọn vẹn một lần sau khi xong.
5. Sau khi trả lời xong: kiểm tra `ContextUsageBadge` cập nhật số token đúng như một lượt chat không-stream (so với hành vi trước R-04).
6. Đóng mở lại app (hoặc chuyển qua lại phiên khác rồi quay lại) → lịch sử hội thoại hiển thị đúng nội dung câu trả lời đã stream.
7. Thử ngắt mạng/đổi base URL sai giữa chừng → xác nhận lỗi hiển thị qua cơ chế phân loại lỗi hiện có (X-02) và nút retry hoạt động.

Test tự động tương ứng (chi tiết ở `tasks.md`):
- `go test ./...` tại `app/core`: unit test `llm.ChatStream` (parse SSE, cộng dồn nội dung, gọi callback đúng số lần) và test `SendMessage` phát đúng event chunk/done, lưu DB/context-usage không đổi so với trước.
- `vitest run` tại `app/ui`: test `useChat.ts` composable với mock IPC + mock wailsjs runtime event, xác nhận message tạm được nối dần đúng theo các chunk giả lập rồi chốt bằng kết quả `SendMessage`.
