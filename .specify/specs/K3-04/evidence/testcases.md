# Test cases: K3-04 — Unwrap JSON lồng khi model tự bọc 2 lớp

## T001/T004/T006 — Tái hiện đúng bug thật, trước và sau khi sửa
- Input: JSON lồng 2 lớp đúng cấu trúc log thật (lớp ngoài 1 block `text`, `Content` là
  code-fence chứa JSON mảng 1 block `text` khác)
- Expected: kết quả cuối là `{Type: text, Content: "Tôi không truy cập trực tiếp vào internet."}`
- Actual (trước sửa): `Content` vẫn là nguyên văn JSON/fence lồng — **FAIL** (red, đúng dự kiến)
- Actual (sau sửa): khớp — **PASS** (`TestParseMessageContentJSONLongHaiLop`)

## T002 — Nhiều block lớp ngoài, không unwrap nhầm
- Input: `[{"type":"text","content":"[{\"a\":1}]"},{"type":"file",...}]` (2 block hợp lệ, 1
  block `text` có `Content` trông giống JSON)
- Expected: giữ nguyên 2 block, `Content` của block text không bị thay đổi
- Actual: khớp — PASS (`TestParseMessageContentNhieuBlockLopNgoai_KhongUnwrapNham`)

## T003 — JSON hỏng/không đúng cấu trúc block không bị phá
- Input: `Content` của block ngoài lần lượt là `"[1,2,3]"`, `"[]"`, `` `[{"khong_phai":"block"}]` ``
- Expected: giữ nguyên `Content` gốc, không unwrap nhầm
- Actual: khớp — PASS (`TestParseMessageContentJSONHongKhongBiPha`)

## T006 — Hồi quy toàn bộ `content_test.go`
- 11/11 test trong `internal/history` liên quan `ParseMessageContent` PASS, bao gồm
  `TestSerializeThenParseRoundtrip` — không hồi quy

## T007 — Hồi quy toàn bộ `app/core`
- `go test ./...` toàn bộ PASS, không có package FAIL (xem `full-test-output.txt`)
- `go vet ./internal/history/...`: sạch, không cảnh báo

## Log chạy test (tổng kết)

```
=== RUN   TestParseMessageContentJSONBlockHopLe
--- PASS: TestParseMessageContentJSONBlockHopLe (0.00s)
=== RUN   TestParseMessageContentJSONBoKhoiFenceMarkdown
--- PASS: TestParseMessageContentJSONBoKhoiFenceMarkdown (0.00s)
=== RUN   TestParseMessageContentFenceKhongPhaiJson
--- PASS: TestParseMessageContentFenceKhongPhaiJson (0.00s)
=== RUN   TestParseMessageContentPlainTextCu
--- PASS: TestParseMessageContentPlainTextCu (0.00s)
=== RUN   TestParseMessageContentMarkerCu
--- PASS: TestParseMessageContentMarkerCu (0.00s)
=== RUN   TestParseMessageContentMarkerCuThieuDuoiMd
--- PASS: TestParseMessageContentMarkerCuThieuDuoiMd (0.00s)
=== RUN   TestParseMessageContentRong
--- PASS: TestParseMessageContentRong (0.00s)
=== RUN   TestParseMessageContentDuLieuHong
--- PASS: TestParseMessageContentDuLieuHong (0.00s)
=== RUN   TestParseMessageContentJSONLongHaiLop
--- PASS: TestParseMessageContentJSONLongHaiLop (0.00s)
=== RUN   TestParseMessageContentNhieuBlockLopNgoai_KhongUnwrapNham
--- PASS: TestParseMessageContentNhieuBlockLopNgoai_KhongUnwrapNham (0.00s)
=== RUN   TestParseMessageContentJSONHongKhongBiPha
--- PASS: TestParseMessageContentJSONHongKhongBiPha (0.00s)
=== RUN   TestSerializeThenParseRoundtrip
--- PASS: TestSerializeThenParseRoundtrip (0.00s)
PASS
ok  	sora-agent-studio/core/internal/history	0.557s

go test ./... (toàn bộ app/core): tất cả package PASS, không có package FAIL.
```
