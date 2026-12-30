# Điều tra thật: lỗi crawl w3schools.com/html/ (K3-02)

Fetch thật `https://www.w3schools.com/html/` qua `webcrawl.Fetch` + `webcrawl.ExtractMarkdown`
(môi trường implement có internet ra ngoài):

- `Fetch` trả `status=200`, `bodyLen=280038` — **không** bị chặn 403, không timeout.
- `ExtractMarkdown` (trước khi sửa) trả `title="HTML Tutorial"`, `mdLen=452` — **trên** ngưỡng
  `K-08` (200 ký tự) nên không báo lỗi, nhưng nội dung là khối quảng cáo "Track Your Progress /
  Create a W3Schools account..." — hoàn toàn không liên quan tới bài học HTML.

## Điểm từng candidate (top, công thức cũ `score = textLen - 2*linkLen`)

```
score=394 text=414 link=10 tag=div class=ws-hide-on-logged-in   ← bị chọn (SAI — quảng cáo)
score=287 text=307 link=10 tag=div class=left-panel
score=287 text=307 link=10 tag=div class=containerlog
score=256 text=256 link=0  tag=div id=err_message
score=156 text=280 link=62 tag=div class=cert-section
score=135 text=135 link=0  tag=div class=adv-promo-copy
score=129 text=167 link=19 tag=div class=ws-cert-col ...
score=115 text=1599 link=742 tag=div class=w3-col l10 m12 w3-white id=main   ← nội dung THẬT, bị vùi
score=109 text=145 link=18 tag=div class=cert-card
score=105 text=1609 link=752 tag=div class=w3-row
...
```

`div#main` (nội dung bài học HTML thật, 1599 ký tự text) có 742 ký tự nằm trong các thẻ `<a>`
(link "Try it Yourself", link sang bài liên quan — rất nhiều trong 1 trang tutorial), nên bị phạt
`2*742=1484` điểm, chỉ còn `115` — thua xa khối quảng cáo nhỏ không có link nào (`394`).

## Điểm sau khi đổi công thức `score = textLen - linkLen` (1x)

```
score=857 text=1599 link=742 tag=div id=main            ← nội dung THẬT, thắng rõ ràng
score=857 text=1609 link=752 tag=div id=belowtopnav
score=857 text=1609 link=752 tag=div class=w3-row
score=404 text=414 link=10  tag=div class=ws-hide-on-logged-in  (điểm cao thứ 2, vẫn thua xa)
...
```

**Kết luận**: hệ số phạt `2x` quá nặng với trang tutorial/doc có nhiều link chéo hợp lệ trong nội
dung chính. Đổi sang `1x` khiến `div#main` (nội dung thật) thắng rõ ràng (857 vs 404), đồng thời
vẫn giữ nguyên tính năng loại sidebar/nav toàn-link của `K-09` (xem T004 — test
`TestExtractMarkdown_KhongBiSidebarDanhLua` vẫn pass: sidebar có `textLen == linkLen` → điểm `1x`
= 0, vẫn thua nội dung thật có điểm dương).
