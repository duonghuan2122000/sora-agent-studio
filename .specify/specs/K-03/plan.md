# Kế hoạch triển khai: K-03 — Trích nội dung chính từ HTML sang Markdown

## File sẽ thêm/sửa

- `app/core/internal/webcrawl/extract.go` (mới) — `ExtractMarkdown(htmlSrc string) (title, markdown string, err error)`:
  - Parse bằng `golang.org/x/net/html.Parse` (đã có trong `go.mod` indirect, import trực tiếp sẽ tự lên direct khi `go mod tidy`/build).
  - `findFirst(n *html.Node, tag string) *html.Node` — DFS tìm node đầu tiên khớp tag.
  - Tiêu đề: `findFirst(doc, "title")` → lấy text con.
  - Vùng nội dung chính: ưu tiên `<main>`, rồi `<article>`, cuối cùng `<body>` (fallback toàn bộ document nếu không có `<body>` — HTML lỗi).
  - Duyệt đệ quy vùng nội dung chính, bỏ qua hẳn (không đệ quy tiếp) các thẻ `script`/`style`/`nav`/`footer`; với `h1`-`h6` → `"#"*n + text`; với `p` → đoạn text; với `ul`/`ol` → từng `li` thành dòng `- text`; các thẻ khác (`div`, `section`...) chỉ đệ quy xuống con, không tự sinh block.
  - Ghép các block bằng `"\n\n"`.
- `app/core/internal/webcrawl/extract_test.go` (mới) — test theo FR-001..FR-006.
- `.specify/specs/K-03/evidence/summary.md`.

## Quyết định kỹ thuật chính

1. Không dùng thuật toán readability phức tạp — chỉ ưu tiên `<main>`/`<article>` nếu có, fallback `<body>` (đúng giả định trong spec).
2. Bỏ qua hoàn toàn subtree của `script`/`style`/`nav`/`footer` (không đệ quy vào con) — khác với heading/paragraph là dừng đệ quy sau khi đã lấy text (tránh lặp lại text con dưới dạng block riêng).
3. Text thô nằm trực tiếp ngoài `p`/heading/list (không bọc thẻ) bị bỏ qua ở mức cơ bản này — chấp nhận theo giả định "Markdown ở mức cơ bản" trong spec.

## Rủi ro / điểm cần chú ý

- Không xử lý bảng (`<table>`) và không giữ link — đã ghi rõ trong "Ngoài phạm vi" của spec.
