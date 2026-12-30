# Kế hoạch: K-09 — Nâng cấp trích nội dung chính theo thuật toán kiểu Readability

## File thêm/sửa

- `app/core/internal/webcrawl/extract.go`: thêm `contentScoreText`/`collectCandidates`/`pickContentRoot`; `ExtractMarkdown` dùng `pickContentRoot(doc)` thay cho chuỗi `findFirst(main)→findFirst(article)→findFirst(body)` hiện có.
- `app/core/internal/webcrawl/extract_test.go`: thêm test HTML có sidebar (link ngắn, bọc `article`) xen giữa 1 `div` chứa bài viết thật.

## Thuật toán (heuristic đơn giản, không phải Readability.js đầy đủ)

- `collectCandidates`: duyệt toàn bộ DOM (bỏ qua hẳn subtree `script`/`style`/`nav`/`footer` — dùng lại `skippedTags` của `K-03`), gom mọi node có tag `article`/`main`/`div`/`section`/`body`.
- `contentScoreText(n)`: duyệt đệ quy subtree của `n` (cũng bỏ qua `skippedTags`), cộng độ dài text của mọi `p`/`li`/`h1`-`h6` vào `textLen`, cộng độ dài text của mọi `a` vào `linkLen`.
- Điểm mỗi candidate = `textLen - 2*linkLen` (phạt gấp đôi link so với nội dung thật — sidebar/nav dạng danh sách link sẽ có điểm âm vì toàn bộ text của nó vừa là `li` vừa nằm trong `a`, bị trừ nhiều hơn cộng).
- Chọn candidate điểm cao nhất làm `root` cho `extractBlocks` (giữ nguyên `extractBlocks` không đổi). Nếu không candidate nào điểm dương → fallback `<body>` như hành vi cũ.

## Rủi ro

- Heuristic đơn giản, có thể vẫn chọn sai với trang có cấu trúc rất khác thường — chấp nhận, đây là hạng mục không bắt buộc, cải thiện tương đối so với "tìm cứng tên thẻ" trước đó, không cam kết chính xác tuyệt đối.
