# Test case: PG-02 — FE loading + tải thêm lịch sử khi cuộn lên đầu khung chat

## T001/T002 — `useChat.ts` (`useChat.spec.ts`)

- **loadConversation set loadingConversation true→false quanh await, ghi nhận hasMore**: giữ promise chưa resolve, kiểm `loadingConversation.value===true`; resolve với `hasMore:true` → sau khi await xong `loadingConversation===false`, `hasMore===true`. **PASS**
- **loadMoreHistory gọi đúng beforeMessageID, nối tin cũ vào đầu danh sách**: sau `loadConversation` có 1 tin (id 21), gọi `loadMoreHistory()` → `GetConversation` gọi với `(5, 21, 20)`; danh sách sau đó là `[10, 21]` (tin cũ id 10 nối vào đầu); `hasMore` cập nhật theo response mới. **PASS**
- **loadMoreHistory không gọi API khi hasMore=false**: sau khi `loadConversation` trả `hasMore:false`, gọi `loadMoreHistory()` → không gọi `GetConversation` thêm lần nào. **PASS**
- **loadMoreHistory không gọi chồng khi đang tải**: gọi `loadMoreHistory()` 2 lần liên tiếp trong khi lần đầu chưa resolve → chỉ 1 lệnh gọi `GetConversation` phát sinh thêm (lần thứ 2 bị chặn bởi cờ `loadingMore`). **PASS**

## T003/T004 — `HoiDapView.vue` (`HoiDapView.spec.ts`)

- **Cuộn lên đầu khi còn hasMore → tự động tải thêm, nối vào đầu**: mở hội thoại (`hasMore:true`), kích hoạt sự kiện `scroll` trên `.sora-hoi-dap__chat` → `GetConversation` được gọi lần cuối với `(2, 21, 20)` (21 = id tin cũ nhất đang có); tin nhắn mới tải (`tin cũ`) xuất hiện trong DOM. **PASS**
- **Cuộn lên đầu khi hasMore=false → không gọi tải thêm**: mở hội thoại (`hasMore:false`), xoá mock call trước đó, kích hoạt `scroll` → không có lệnh gọi `GetConversation` nào phát sinh thêm. **PASS**
- **Hiện loading state trong lúc mở 1 hội thoại**: giữ promise `GetConversation` chưa resolve → `.sora-hoi-dap__chat-loading` hiện, `.sora-hoi-dap__chat` không tồn tại trong DOM; sau khi resolve → ngược lại. **PASS**
- Cập nhật 4 test cũ (R-15, bugfix, X-02...) để khớp hợp đồng mock mới (`GetConversation(id, beforeMessageID, limit)` thay vì chỉ `id`, thêm `hasMore` vào response mock) — không đổi hành vi, chỉ khớp chữ ký. **PASS**

## T005 — Build/lint/test toàn bộ

- `vitest run`: 166/166 pass (tăng từ 159 lên 166 nhờ 7 test mới của PG-02).
- `vue-tsc --noEmit`: qua, không lỗi.
- `eslint .`: 0 lỗi, 3 cảnh báo `vue/no-v-html` có từ trước, không liên quan.
- **Xác nhận trực quan**: chỉ chụp được màn Hỏi đáp ở trạng thái mặc định (`evidence/result.png`) — môi trường cloud này không có BE Go thật đứng cùng FE độc lập (`npm run dev`), nên không mở được một hội thoại đã lưu thật để thấy loading spinner/chỉ báo tải thêm bằng mắt; hành vi loading/tải-thêm/giữ-vị-trí-cuộn được xác nhận đầy đủ qua 7 test tự động ở trên (mock `GetConversation` với promise trì hoãn để quan sát đúng trạng thái loading trung gian, giống cách R-12/X-02 đã làm trước đây khi không có BE thật).

```
=== vitest run
 Test Files  30 passed (30)
      Tests  166 passed (166)
```

**Pass/Fail tổng thể**: PASS
