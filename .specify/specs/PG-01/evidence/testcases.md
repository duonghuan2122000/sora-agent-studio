# Test case: PG-01 — Phân trang lịch sử hội thoại (BE)

## T002/T003 — Phân trang `Repository.GetConversation`

- **TestGetConversationPaginated**: hội thoại 25 tin nhắn → trang đầu (`beforeMessageID=0, limit=20`) trả đúng 20 tin nhắn gần nhất (id thứ 6..25), `HasMore=true`; trang tiếp (`beforeMessageID` = id tin nhắn cũ nhất trang 1) trả đúng 5 tin nhắn còn lại (id 1..5), `HasMore=false`; gọi tiếp lần 3 → rỗng, `HasMore=false`. **PASS**
- **TestGetConversationPaginatedUnderLimit**: hội thoại 5 tin nhắn, `limit=20` → trả đủ 5, `HasMore=false`. **PASS**
- **TestGetConversationByID/NotFound/SaveMessageAppendsAndOrders**: cập nhật chữ ký gọi (`repo.GetConversation(id, 0, 0)` = không giới hạn) — vẫn đúng hành vi cũ. **PASS**

## T004/T005 — `App.GetConversation` mặc định 20, luồng SendMessage không bị cắt

- `App.GetConversation` ép `limit=20` khi `limit<=0` trước khi gọi repository — khớp tiêu chí "API công khai mặc định trả 20".
- Call site nội bộ (`SendMessage` build ngữ cảnh model) đổi thành `a.history.GetConversation(id, 0, 0)` — `limit=0` ở tầng repository là "không giới hạn", giữ nguyên toàn bộ lịch sử cho model, không hồi quy (FR-005). Xác nhận bằng đọc code + test `internal/history` (lớp dưới, không phụ thuộc `App`) — không có test riêng cho `App.GetConversation`/`SendMessage` trong repo từ trước (đã kiểm tra, các luồng này test qua `internal/*` và FE mock), không có test nào vỡ sau khi đổi 2 call site.

## T006 — Build/type-check xuyên suốt

- `go build -tags gtk3 ./internal/... ./pkg/...`: qua, không lỗi.
- `go test -tags gtk3 ./...` (trừ package `sora-agent-studio/core` gốc — build thất bại do thiếu header dev `gtk+-3.0`/`webkit2gtk-4.1` trong môi trường cloud này, không cài được qua `apt`, lỗi **có từ trước, không liên quan thay đổi PG-01** — xem `wiki/pages/moi-truong-thi-cong.md`): toàn bộ package còn lại `ok`.
- Regenerate Wails bindings (`wails3 generate bindings -f "-tags gtk3" -ts`) → `GetConversation(id: number, beforeMessageID: number, limit: number)` khớp chữ ký Go mới; copy sang `app/ui/bindings`.
- `app/ui/src/composables/useChat.ts` (`loadConversation`) gọi `GetConversation(id, 0, 0)`.
- `vue-tsc --noEmit`: qua, không lỗi.
- `vitest run`: 159/159 pass (mock `GetConversation` trong `AppShell.spec.ts`/`HoiDapView.spec.ts` chỉ forward tham số `id`, không cần sửa vì wrapper không quan tâm tham số thừa).
- `eslint .`: 0 lỗi, 3 cảnh báo `vue/no-v-html` có từ trước, không liên quan.

## Tổng kết

```
=== go test -tags gtk3 ./internal/history/... -v (trích)
--- PASS: TestGetConversationByID (0.00s)
--- PASS: TestGetConversationNotFound (0.00s)
--- PASS: TestSaveMessageAppendsAndOrders (0.00s)
--- PASS: TestSaveMessageNotFound (0.00s)
--- PASS: TestGetConversationPaginated (0.00s)
--- PASS: TestGetConversationPaginatedUnderLimit (0.00s)
PASS

=== vitest run
 Test Files  30 passed (30)
      Tests  159 passed (159)
```

**Pass/Fail tổng thể**: PASS
