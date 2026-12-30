# Test cases: K3-02 — Sửa lỗi chọn sai vùng nội dung khi crawl trang nhiều liên kết chéo

## T001 — Điều tra thật nguyên nhân gốc
- Xem chi tiết: [`dieu-tra.md`](./dieu-tra.md)
- Kết luận: fetch 200 OK, nhưng `pickContentRoot` (công thức `2x link penalty`) chọn nhầm khối
  quảng cáo (`div.ws-hide-on-logged-in`, điểm 394) thay vì nội dung bài học thật
  (`div#main`, điểm chỉ 115 do bị phạt nặng vì 742 ký tự link hợp lệ trong nội dung).

## T002 — Test mới mô phỏng đúng tình huống lỗi
- Input: HTML có khối quảng cáo ngắn không link + khối nội dung chính dài với vài link "Xem
  thêm" hợp lệ (`TestExtractMarkdown_NoiDungThatNhieuLinkCheo`)
- Expected: chọn đúng khối nội dung chính, không lẫn nội dung quảng cáo
- Actual: PASS (sau khi sửa T003; FAIL trước khi sửa — đã xác nhận red-green)

## T003 — Sửa `extract.go`
- Đổi `score := textLen - 2*linkLen` → `score := textLen - linkLen`
- Bỏ `"body"` khỏi `candidateTags` (phát hiện khi chạy test: với công thức nhẹ hơn, `body` —
  superset mọi candidate — dễ hoà/thắng candidate cụ thể chỉ vì cộng dồn thêm nội dung không
  liên quan; vẫn giữ `body` làm fallback cuối trong `pickContentRoot`)

## T004 — Hồi quy `internal/webcrawl`
- Toàn bộ test cũ (`K-01`, `K-02`, `K-03`, `K-04`, `K-07`, `K-09`) + test mới đều PASS, bao
  gồm `TestExtractMarkdown_KhongBiSidebarDanhLua` (sidebar toàn link vẫn bị loại đúng)

## T005 — Xác nhận SC-001 bằng fetch thật
- Xem chi tiết: [`xac-nhan-sau-sua.md`](./xac-nhan-sau-sua.md)
- Fetch lại `https://www.w3schools.com/html/` sau khi sửa → nội dung trích ra là bài học HTML
  thật ("Learning by Examples", "Try it Yourself", "HTML Examples"), không còn quảng cáo

## T006 — Hồi quy toàn bộ `app/core`
- `go test ./...` toàn bộ PASS, không có package FAIL (xem `full-test-output.txt`)

## Log chạy test (tổng kết)

```
=== RUN   TestExtractMarkdown_BoNavFooterScriptStyle
--- PASS: TestExtractMarkdown_BoNavFooterScriptStyle (0.00s)
=== RUN   TestExtractMarkdown_KhongCoTitle
--- PASS: TestExtractMarkdown_KhongCoTitle (0.00s)
=== RUN   TestExtractMarkdown_KhongCoCauTrucRoRang
--- PASS: TestExtractMarkdown_KhongCoCauTrucRoRang (0.00s)
=== RUN   TestExtractMarkdown_KhongBiSidebarDanhLua
--- PASS: TestExtractMarkdown_KhongBiSidebarDanhLua (0.00s)
=== RUN   TestExtractMarkdown_NoiDungThatNhieuLinkCheo
--- PASS: TestExtractMarkdown_NoiDungThatNhieuLinkCheo (0.00s)
=== RUN   TestExtractMarkdown_RongKhongCrash
--- PASS: TestExtractMarkdown_RongKhongCrash (0.00s)
PASS
ok  	sora-agent-studio/core/internal/webcrawl	0.148s

go test ./... (toàn bộ app/core): tất cả package PASS, không có package FAIL.
go vet ./internal/webcrawl/...: sạch, không cảnh báo.
```
