# Test cases: K3-03 — Xác nhận lỗi crawl được báo rõ ràng, không bị im lặng

## T001 — Chạy lại test BE đã có (K-05)
- `TestSendMessageWithURL_CrawlLoi_TraLoiRoRang`: crawl lỗi → `SendMessage` trả lỗi, không lưu
  message assistant — PASS (log: `evidence/t001-output.txt`)
- `TestSendMessageWithURL_CrawlThanhCong_DuaVaoThamKhao`, `TestSendMessageWithURLVaFile_CaHaiNguonThamKhao`
  — PASS, không hồi quy

## T002 — Test mới: URL lỗi + file đính kèm
- Input: câu hỏi `"so sánh https://example.com/loi với báo cáo"` kèm `fileID` hợp lệ, mock
  `crawlURL` trả lỗi timeout
- Expected: `SendMessage` trả lỗi, model KHÔNG được gọi, chỉ còn message user trong lịch sử
- Actual: khớp — PASS (`TestSendMessageWithURLLoiVaFile_KhongAmThamBoQua`)
- Trước khi thêm task này, coverage cho tổ hợp "URL lỗi + file" **chưa tồn tại** — đây là test
  mới có giá trị, không chỉ là xác nhận suông

## T003 — Hồi quy toàn bộ `TestSendMessage*`
- 19 test case `TestSendMessage*` trong `app_test.go` đều PASS (gồm test mới T002)

## T004 — Trích dẫn FE xác nhận hiển thị đúng
- Xem chi tiết: [`xac-nhan-fe.md`](./xac-nhan-fe.md)
- `useChat.ts` dòng 153-156: mọi lỗi IPC (gồm lỗi crawl) gán `error.value = message` (nguyên văn)
- `HoiDapView.vue` dòng 344-349: `:message="chatError"` truyền thẳng nội dung lỗi thật

## T005 — Test FE mới mô phỏng lỗi crawl thật
- Input: `sendMessageMock` reject với message
  `'lấy nội dung trang "https://example.com" thất bại: tải trang thất bại: timeout'`
- Expected: `chat.error.value` đúng bằng message đó, `chat.errorKind.value === 'unknown'`
- Actual: khớp — PASS

## T006 — Chạy vitest `useChat.spec.ts`
- 20/20 test PASS (bao gồm test mới T005), không hồi quy

## T007 — Hồi quy toàn bộ `app/core`
- `go test ./...` toàn bộ PASS, không có package FAIL (xem `full-test-output.txt`)

## T008 — Kết luận
- Xem [`ket-luan.md`](./ket-luan.md): giả thuyết "lỗi crawl bị nuốt im lặng" đã sai; đường lỗi
  `K-05`+`X-02` hoạt động đúng từ trước; khuyến nghị cho `K3-05`

## Log chạy test (tổng kết)

```
BE (go test . -v -run TestSendMessage):
=== RUN   TestSendMessageWithURL_CrawlThanhCong_DuaVaoThamKhao
--- PASS: TestSendMessageWithURL_CrawlThanhCong_DuaVaoThamKhao (0.00s)
=== RUN   TestSendMessageWithURL_CrawlLoi_TraLoiRoRang
--- PASS: TestSendMessageWithURL_CrawlLoi_TraLoiRoRang (0.00s)
=== RUN   TestSendMessageWithURLVaFile_CaHaiNguonThamKhao
--- PASS: TestSendMessageWithURLVaFile_CaHaiNguonThamKhao (0.00s)
=== RUN   TestSendMessageWithURLLoiVaFile_KhongAmThamBoQua
--- PASS: TestSendMessageWithURLLoiVaFile_KhongAmThamBoQua (0.00s)
PASS (19/19 TestSendMessage* tests)

FE (npx vitest run src/composables/useChat.spec.ts):
Test Files  1 passed (1)
Tests  20 passed (20)

go test ./... (toàn bộ app/core): tất cả package PASS, không có package FAIL.
```
