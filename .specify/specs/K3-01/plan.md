# Kế hoạch triển khai: K3-01 — Xác nhận ExtractURL nhận URL giữa câu tiếng Việt

File thêm/sửa:
- `app/core/internal/webcrawl/detect_test.go` — thêm test case: URL giữa câu tiếng Việt kèm `?` cuối câu (case lỗi thật), URL kèm dấu `.` cuối câu, email không bị nhận nhầm, URL trong ngoặc, URL có query string trước dấu `?` kết câu.
- `app/core/internal/webcrawl/detect.go` — chỉ sửa nếu bước viết test phát hiện case biên thực sự sai (FR-005); theo đọc mã nguồn hiện tại, dự kiến KHÔNG cần sửa.

Quyết định kỹ thuật chính:
- Test thuần Go (`testing`), bảng test case (table-driven), không cần mock HTTP/SQLite vì `ExtractURL` chỉ xử lý string.
- Test case đầu tiên dùng đúng nguyên văn câu hỏi người dùng đã báo lỗi để làm bằng chứng trực tiếp, không diễn giải lại.
- Không đụng `buildURLContextMessages`/`SendMessage`/`app.go` — nằm ngoài phạm vi (thuộc K3-02/K3-03).

Rủi ro/điểm cần lưu ý:
- Nếu test cho thấy `ExtractURL` đã đúng 100% (như debug thủ công trước đó đã xác nhận), kết luận ghi rõ trong báo cáo: nguyên nhân lỗi người dùng gặp nằm ở bước khác (fetch/extract hoặc đường xử lý lỗi), không phải ở nhận diện URL — chuyển hướng điều tra sang `K3-02`/`K3-03`.
- Không được sửa hành vi đã có của `K-01` khiến test cũ (`detect_test.go` hiện tại) fail.
