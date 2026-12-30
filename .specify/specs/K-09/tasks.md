# Tasks: K-09 — Nâng cấp trích nội dung chính theo thuật toán kiểu Readability

- [X] T001 Thêm `contentScoreText`/`collectCandidates`/`pickContentRoot` vào `app/core/internal/webcrawl/extract.go`, đổi `ExtractMarkdown` dùng hàm mới chọn root
- [X] T002 [P] Viết test trong `extract_test.go`: HTML có sidebar (link ngắn, tag `article`) xen giữa `div` chứa bài viết thật → chọn đúng `div`, không lẫn text sidebar
- [X] T003 Chạy `go build -tags gtk3 ./...`, `go vet -tags gtk3 ./...`, `go test -tags gtk3 ./...` (toàn bộ test cũ của K-03 phải vẫn pass); ghi `.specify/specs/K-09/evidence/testcases.md`
