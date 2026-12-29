# Bằng chứng: K-03 — Trích nội dung chính từ HTML sang Markdown

## File thêm

- `app/core/internal/webcrawl/extract.go` — `ExtractMarkdown(htmlSrc string) (title, markdown string, err error)`:
  - Parse bằng `golang.org/x/net/html` (promote lên direct dependency qua `go mod tidy`, không thêm dependency mới).
  - Tiêu đề: text của `<title>` (rỗng nếu không có).
  - Vùng nội dung chính: ưu tiên `<main>`, rồi `<article>`, fallback `<body>`.
  - `extractBlocks`: bỏ qua hoàn toàn subtree `script`/`style`/`nav`/`footer`; `h1`-`h6` → `#`×n + text; `p` → đoạn text; `ul`/`ol` → từng `li` thành `- text`; thẻ khác chỉ đệ quy xuống con.
- `app/core/internal/webcrawl/extract_test.go` — 4 test.

## T002 — test case

```
TestExtractMarkdown_BoNavFooterScriptStyle  — HTML đủ nav/script/article/footer → output chỉ còn title + heading/p/list của article, không còn text rác, không còn thẻ HTML
TestExtractMarkdown_KhongCoTitle            — không có <title> → title rỗng, không lỗi
TestExtractMarkdown_KhongCoCauTrucRoRang    — HTML chỉ có <p> rời rạc (không body/main/article) → vẫn trích đúng nội dung (fallback doc)
TestExtractMarkdown_RongKhongCrash          — input rỗng → không crash, kết quả rỗng
```

Kết quả: `go test -tags gtk3 ./internal/webcrawl/... -v` → 15/15 PASS (gồm K-01/K-02 cũ).

## T003 — toàn bộ `app/core`

```
go build -tags gtk3 ./...   → không lỗi
go mod tidy                 → golang.org/x/net promote từ indirect sang direct (chỉ dòng đó đổi trong go.mod)
go test -tags gtk3 ./...    → toàn bộ package PASS
go vet -tags gtk3 ./...     → không lỗi
golangci-lint run --build-tags gtk3 ./internal/webcrawl/...  → 0 issues
```

**SC-001/SC-002 đạt**.

## FR → kết quả

- FR-001 (trích title): `TestExtractMarkdown_BoNavFooterScriptStyle`, `TestExtractMarkdown_KhongCoTitle`.
- FR-002 (bỏ script/style): `TestExtractMarkdown_BoNavFooterScriptStyle` (assert không còn `alert`/`color:red`).
- FR-003 (bỏ nav/footer): `TestExtractMarkdown_BoNavFooterScriptStyle` (assert không còn "Trang chủ"/"Bản quyền").
- FR-004 (heading/p/list → Markdown): `TestExtractMarkdown_BoNavFooterScriptStyle` (assert có `# Tiêu đề chính`, đoạn văn, `- Mục 1`/`- Mục 2`).
- FR-005 (không còn thẻ HTML thô): `TestExtractMarkdown_BoNavFooterScriptStyle` (assert không còn `<`/`>`).
- FR-006 (không crash): `TestExtractMarkdown_RongKhongCrash` — `html.Parse` của Go rất lenient (gần như không trả lỗi với mọi input), nên không demo được nhánh `err != nil` thật; đã đảm bảo bằng thiết kế (mọi lỗi parse đều bọc `fmt.Errorf` trả về, không panic) và test input rỗng xác nhận không crash.
