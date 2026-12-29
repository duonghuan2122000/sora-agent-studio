# Tasks: H-01 — Fix tiêu đề hội thoại vỡ UTF-8

- [x] T001 `app/core/app.go`: `SaveMessage` trim khoảng trắng/xuống dòng + cắt tiêu đề theo rune thay byte
- [x] T002 [P] `app/core/app_test.go`: test câu hỏi tiếng Việt có dấu dài > 80 ký tự → tiêu đề đúng 80 rune không vỡ; test trim khoảng trắng/xuống dòng đầu-cuối
- [x] T003 Chạy `go build ./...` + `go test -count=1 ./...` (app/core), chụp bằng chứng vào `.specify/specs/H-01/evidence/testcases.md`
