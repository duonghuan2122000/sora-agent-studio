# Test cases: K-07 — Set User-Agent giống trình duyệt thật cho crawl URL

## T002: `TestFetch_GuiHeaderGiongTrinhDuyet`

| Input | Expected | Actual |
|---|---|---|
| Request crawl tới mock server | `User-Agent` khác rỗng, không chứa `Go-http-client`; `Accept`/`Accept-Language` khác rỗng | PASS |

## T003: build/vet/test + crawl thử thật

```
$ go build -tags gtk3 ./... && go vet -tags gtk3 ./...
BUILD_OK / VET_OK

$ go test -tags gtk3 ./...
ok toàn bộ package (gồm internal/webcrawl, 18 test trong webcrawl đều PASS)
```

**Crawl thử URL thật trước đây bị 403** (SC-001, xác nhận bằng script tạm `cmd/crawlverify` gọi thẳng `webcrawl.Fetch`+`ExtractMarkdown`, đã xoá sau khi verify xong):

```
URL: https://en.wikipedia.org/wiki/Go_(programming_language)
Trước khi sửa (không có User-Agent): status 403, 126 byte, không trích được nội dung
Sau khi sửa (K-07): status 200, title="Go (programming language) - Wikipedia", len(md)=59023
```
