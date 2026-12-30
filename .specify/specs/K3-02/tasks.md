# Tasks: K3-02 — Sửa lỗi chọn sai vùng nội dung khi crawl trang nhiều liên kết chéo

- [X] T001 Ghi lại bằng chứng điều tra thật (đã thực hiện khi viết spec) vào `.specify/specs/K3-02/evidence/dieu-tra.md`: kết quả fetch + điểm từng candidate (2x vs 1x) cho `https://www.w3schools.com/html/`
- [X] T002 [P] Thêm test `TestExtractMarkdown_NoiDungThatNhieuLinkCheo` trong `app/core/internal/webcrawl/extract_test.go`: HTML mẫu có khối nội dung chính dài (nhiều đoạn văn + vài link hợp lệ dạng "Xem thêm") và khối phụ ngắn không link (mô phỏng quảng cáo) → kỳ vọng chọn đúng khối nội dung chính
- [X] T003 Sửa `app/core/internal/webcrawl/extract.go`: đổi `score := textLen - 2*linkLen` thành `score := textLen - linkLen`, cập nhật comment phía trên cho khớp công thức mới — thêm phát hiện khi chạy test: cũng phải bỏ `"body"` khỏi `candidateTags` (ghi rõ lý do trong `plan.md`)
- [X] T004 Chạy `go test ./internal/webcrawl/... -v`, xác nhận test mới (T002) pass và toàn bộ test cũ (`K-03`/`K-09`, đặc biệt `TestExtractMarkdown_KhongBiSidebarDanhLua`) vẫn pass — không hồi quy
- [X] T005 Xác nhận lại SC-001 bằng fetch thật (thủ công, không đưa vào test tự động): chạy lại extract với `https://www.w3schools.com/html/` sau khi sửa, xác nhận nội dung trích ra là bài học HTML thật, không còn là quảng cáo — ghi kết quả vào `.specify/specs/K3-02/evidence/xac-nhan-sau-sua.md`
- [X] T006 Chạy toàn bộ `go test ./...` trong `app/core` để xác nhận không hồi quy ở package khác, lưu tóm tắt vào `.specify/specs/K3-02/evidence/full-test-output.txt`
- [X] T007 Gộp bằng chứng vào `.specify/specs/K3-02/evidence/testcases.md` theo đúng định dạng chuẩn (mỗi task kiểm thử 1 mục: input/expected/actual/pass-fail) + log tổng kết
