# Test cases: K-09 — Nâng cấp trích nội dung chính theo thuật toán kiểu Readability

## T002: `TestExtractMarkdown_KhongBiSidebarDanhLua`

| Input | Expected | Actual |
|---|---|---|
| HTML có `<article>` là sidebar (3 link ngắn) + `<div>` chứa 2 đoạn văn dài | Markdown không chứa text sidebar ("Liên kết điều hướng"), có đủ 2 đoạn văn thật | PASS |

## T003: build/vet/test (toàn bộ test cũ của K-03 vẫn pass)

```
$ go build -tags gtk3 ./... && go vet -tags gtk3 ./...
BUILD_OK / VET_OK

$ go test -tags gtk3 ./internal/webcrawl/... -v
19 test PASS, gồm 4 test cũ của K-03 (TestExtractMarkdown_BoNavFooterScriptStyle,
TestExtractMarkdown_KhongCoTitle, TestExtractMarkdown_KhongCoCauTrucRoRang,
TestExtractMarkdown_RongKhongCrash) + test mới TestExtractMarkdown_KhongBiSidebarDanhLua

$ go test -tags gtk3 ./...
ok toàn bộ package
```
