# Kế hoạch triển khai: K-05 — Ghép crawl URL vào luồng Hỏi đáp

## File sẽ thêm/sửa

- `app/core/app.go`:
  - Thêm field `webcrawl *webcrawl.Repository` vào `App` struct; khởi tạo `a.webcrawl = webcrawl.New(db)` trong `ServiceStartup`.
  - Hằng số `webCrawlCacheTTL = 6 * time.Hour`.
  - `var crawlURL = func(rawURL string) (title, md string, err error) { ... }` (package-level, test-swappable giống pattern `fetchClient` ở `K-02`) — gọi `webcrawl.Fetch` rồi `webcrawl.ExtractMarkdown`.
  - `func (a *App) buildURLContextMessages(url string) ([]llm.ChatMessage, error)`: `emitProcessingStep("Đang tải nội dung trang web", Doing)` → `a.webcrawl.GetOrCrawl(url, webCrawlCacheTTL, func() (string, string, error) { return crawlURL(url) })` → lỗi thì trả lỗi kèm ngữ cảnh; thành công thì `emitProcessingStep(..., Done)` rồi trả `[]llm.ChatMessage{{Role: "user", Content: analysis.BuildReferenceBlock(url, "", title+"\n\n"+md)}}` (ghép title vào đầu content thay vì dùng tham số `heading` của `BuildReferenceBlock`, vì `heading` ngữ nghĩa là "mục trong tài liệu", không khớp "tiêu đề trang").
  - Trong `SendMessage`: sau đoạn `fileContextMsgs`, thêm nhánh `if url, ok := webcrawl.ExtractURL(content); ok { urlContextMsgs, err = a.buildURLContextMessages(url); ... }`, append `urlContextMsgs` vào `chatHistory` sau `fileContextMsgs` (không loại trừ nhau — FR-005).
- `app/core/app_test.go`: thêm `webcrawl: webcrawl.New(db)` vào `newTestApp`; thêm test mới cho K-05 (swap `crawlURL` trong lúc test).
- `.specify/specs/K-05/evidence/summary.md`.

## Quyết định kỹ thuật chính

1. Tái dùng `analysis.BuildReferenceBlock` nguyên vẹn (không sửa làn `A`) — chỉ đổi cách gọi (title ghép vào content).
2. `crawlURL` là package-level var trong `main` (giống `fetchClient` ở `webcrawl`) để test không cần mock SSRF/mạng thật — swap trực tiếp trong `app_test.go`.
3. Không thêm field mới vào `types.ChatReply`/`Message` — K-05 chỉ đảm bảo model nhận đúng dữ liệu tham khảo; hiển thị lại nội dung crawl cho người dùng (nếu cần) là phạm vi `K-06`, tự quyết cách lấy dữ liệu khi làm.

## Rủi ro / điểm cần chú ý

- `buildURLContextMessages` lỗi sẽ làm `SendMessage` trả lỗi toàn bộ (giống `buildFileContextMessages`) — câu hỏi người dùng đã lưu trước đó (`SaveMessage`) vẫn còn, khớp hành vi lỗi đã có của `X-02` (giữ nguyên câu hỏi, không mất).
