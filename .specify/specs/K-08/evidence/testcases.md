# Test cases: K-08 — Báo lỗi rõ ràng khi crawl trang không đủ nội dung (SPA)

## T002: `TestExtractCrawledMarkdown_SpaRong_BaoLoiRoRang` / `TestExtractCrawledMarkdown_BaiVietBinhThuong_VanThanhCong`

| Input | Expected | Actual |
|---|---|---|
| HTML dạng SPA (`<div id="root"></div>` rỗng) | `extractCrawledMarkdown` trả lỗi rõ ràng | PASS |
| HTML bài viết tĩnh, nội dung đủ dài | Vẫn trả thành công, đúng title/markdown | PASS |

## T003: build/vet/test

```
$ go build -tags gtk3 ./... && go vet -tags gtk3 ./...
BUILD_OK / VET_OK

$ go test -tags gtk3 ./...
ok toàn bộ package (gồm core, 2 test mới TestExtractCrawledMarkdown_* đều PASS)
```
