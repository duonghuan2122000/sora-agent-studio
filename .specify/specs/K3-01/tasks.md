# Tasks: K3-01 — Xác nhận ExtractURL nhận URL giữa câu tiếng Việt

- [X] T001 Đọc `app/core/internal/webcrawl/detect.go` và `detect_test.go` hiện có, liệt kê test case đã tồn tại để tránh trùng lặp
- [X] T002 Thêm test case trong `app/core/internal/webcrawl/detect_test.go`: nguyên văn câu hỏi người dùng báo lỗi (`"Bạn có truy cập được trang https://www.w3schools.com/html/ không?"`) → kỳ vọng `ok=true`, URL đúng không dính ký tự thừa
- [X] T003 Thêm test case: URL kèm dấu `.` cuối câu; URL trong ngoặc đơn `(...)`; URL có query string (`?x=1&y=2`) ngay trước dấu `?` kết câu tiếng Việt khác
- [X] T004 Thêm test case: câu chứa địa chỉ email (không có scheme `http(s)://`) → `ExtractURL` không nhận nhầm là URL
- [X] T005 [P] Chạy `go test ./internal/webcrawl/... -v -run TestExtractURL` (hoặc tên hàm test tương ứng), ghi kết quả vào `.specify/specs/K3-01/evidence/test-output.txt`
- [X] T006 Nếu T002–T004 phát hiện case thực sự sai: sửa `app/core/internal/webcrawl/detect.go` theo FR-005, chạy lại T005 tới khi pass (red-green) — **không cần sửa**, mọi case đều pass ngay từ đầu
- [X] T007 Chạy toàn bộ `go test ./...` trong `app/core` để xác nhận không hồi quy, lưu tóm tắt vào `.specify/specs/K3-01/evidence/full-test-output.txt`
- [X] T008 Viết báo cáo kết luận ngắn trong `.specify/specs/K3-01/evidence/ket-luan.md`: ExtractURL có đúng hay không với case người dùng báo lỗi, có sửa gì không, hướng điều tra tiếp theo cho K3-02/K3-03
