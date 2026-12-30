# Test cases: K3-01 — Xác nhận ExtractURL nhận URL giữa câu tiếng Việt

## T002 — Nguyên văn câu hỏi người dùng báo lỗi
- Input: `"Bạn có truy cập được trang https://www.w3schools.com/html/ không?"`
- Expected: `("https://www.w3schools.com/html/", true)`
- Actual: khớp — PASS (`TestExtractURL_CauHoiNguoiDungBaoLoi`)

## T003a — URL kèm dấu `.` cuối câu
- Input: `"Xem trang https://example.com/page."`
- Expected: `("https://example.com/page", true)`
- Actual: khớp — PASS (`TestExtractURL_DauCauCuoiCau`, đã có sẵn)

## T003b — URL trong ngoặc đơn
- Input: `"Xem trang này (https://example.com/page) nhé"`
- Expected: `("https://example.com/page", true)`
- Actual: khớp — PASS (`TestExtractURL_TrongNgoac`, đã có sẵn)

## T003c — Query string trước dấu `?` kết câu
- Input: `"Xem trang https://example.com/search?x=1&y=2 có đúng không?"`
- Expected: `("https://example.com/search?x=1&y=2", true)`
- Actual: khớp — PASS (`TestExtractURL_QueryStringTruocDauCauHoi`)

## T004 — Email không bị nhận nhầm là URL
- Input: `"Liên hệ qua email abc@example.com nhé"`
- Expected: `ok=false`
- Actual: khớp — PASS (`TestExtractURL_KhongCoUrl`, đã có sẵn)

## Kết luận
ExtractURL hoạt động đúng với mọi case trên — không cần sửa `detect.go` (T006 bỏ qua, không
có case sai cần fix). Xem `evidence/ket-luan.md` để biết hướng điều tra tiếp theo.

## Log chạy test (tổng kết)

```
=== RUN   TestExtractURL_UrlGiuaCau
--- PASS: TestExtractURL_UrlGiuaCau (0.00s)
=== RUN   TestExtractURL_KhongCoUrl
--- PASS: TestExtractURL_KhongCoUrl (0.00s)
=== RUN   TestExtractURL_NhieuUrl_LayCaiDau
--- PASS: TestExtractURL_NhieuUrl_LayCaiDau (0.00s)
=== RUN   TestExtractURL_DauCauCuoiCau
--- PASS: TestExtractURL_DauCauCuoiCau (0.00s)
=== RUN   TestExtractURL_TrongNgoac
--- PASS: TestExtractURL_TrongNgoac (0.00s)
=== RUN   TestExtractURL_TrongNgoacKep
--- PASS: TestExtractURL_TrongNgoacKep (0.00s)
=== RUN   TestExtractURL_CauHoiNguoiDungBaoLoi
--- PASS: TestExtractURL_CauHoiNguoiDungBaoLoi (0.00s)
=== RUN   TestExtractURL_QueryStringTruocDauCauHoi
--- PASS: TestExtractURL_QueryStringTruocDauCauHoi (0.00s)
PASS
ok  	sora-agent-studio/core/internal/webcrawl	0.121s

go test ./... (toàn bộ app/core): tất cả package PASS, không có package FAIL.
```
