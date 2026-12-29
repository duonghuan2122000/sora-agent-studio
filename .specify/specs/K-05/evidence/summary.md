# Bằng chứng: K-05 — Ghép crawl URL vào luồng Hỏi đáp

## File sửa

- `app/core/app.go`: thêm field `webcrawl *webcrawl.Repository`, khởi tạo trong `ServiceStartup`; hằng `webCrawlCacheTTL = 6*time.Hour`; `var crawlURL` package-level (test-swappable) gọi `webcrawl.Fetch`+`webcrawl.ExtractMarkdown`; `buildURLContextMessages(url)` dùng `a.webcrawl.GetOrCrawl` + `analysis.BuildReferenceBlock`; nhánh mới trong `SendMessage`: `webcrawl.ExtractURL(content)` → nếu có URL, lỗi crawl thì trả lỗi (không gọi LLM), thành công thì ghép `urlContextMsgs` vào `chatHistory` sau `fileContextMsgs` (không loại trừ nhau).
- `app/core/app_test.go`: thêm `webcrawl` vào `newTestApp`, helper `withCrawlURL` (swap `crawlURL`, restore qua `t.Cleanup`), 3 test mới.

## Test case (T002)

```
TestSendMessageWithURL_CrawlThanhCong_DuaVaoThamKhao — mock crawlURL trả nội dung; request gửi tới model (đọc qua httptest.Server) có chứa nội dung trang + nhãn "DỮ LIỆU THAM KHẢO"
TestSendMessageWithURL_CrawlLoi_TraLoiRoRang        — mock crawlURL trả lỗi; SendMessage trả lỗi, model KHÔNG được gọi (httptest handler tự t.Fatal nếu bị gọi), chỉ còn message user đã lưu
TestSendMessageWithURLVaFile_CaHaiNguonThamKhao     — câu hỏi có cả URL và file; request tới model chứa cả 2 nguồn tham khảo
```

Toàn bộ test `SendMessage` cũ (12 test, không chứa URL) không bị ảnh hưởng — `ExtractURL` không khớp nên nhánh mới là no-op.

Kết quả: `go test -tags gtk3 ./...` → toàn bộ package PASS (package chính 15 test, gồm 12 cũ + 3 K-05 mới).

## T003 — build/vet/lint

```
go build -tags gtk3 ./...                                        → không lỗi
go test -tags gtk3 ./...                                         → toàn bộ PASS
go vet -tags gtk3 ./...                                           → không lỗi
golangci-lint run --build-tags gtk3 . ./internal/webcrawl/...    → 0 issues (chỉ scope file đã sửa)
```

Ghi chú: `golangci-lint run --build-tags gtk3 ./...` (toàn repo) báo 12 issues cũ ở `internal/files`, `internal/parser`, `internal/update`, `internal/connections` — xác nhận qua `git diff --stat master -- <các file đó>` không có diff, tức pre-existing từ trước K-05, không phải do thay đổi này.

**SC-001/SC-002/SC-003 đạt**.

## FR → kết quả

- FR-001/FR-002 (lấy nội dung trang, bọc chống prompt-injection): `TestSendMessageWithURL_CrawlThanhCong_DuaVaoThamKhao`.
- FR-003 (lỗi crawl → báo rõ, không gọi LLM dữ liệu rỗng): `TestSendMessageWithURL_CrawlLoi_TraLoiRoRang`.
- FR-004 (không URL → hành vi không đổi): toàn bộ test `SendMessage` cũ vẫn pass nguyên vẹn.
- FR-005 (có cả URL + file): `TestSendMessageWithURLVaFile_CaHaiNguonThamKhao`.
- FR-006 (ProcessingSteps đúng bước): `emitProcessingStep("Đang tải nội dung trang web", ...)` gọi trong `buildURLContextMessages`, theo đúng pattern đã có của `buildFileContextMessages` (không viết test riêng cho event emit, theo quy ước test hiện có của codebase chỉ assert qua kết quả/behavior, không assert emit event).
