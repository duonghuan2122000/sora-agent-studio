# Spec: Sửa streaming chưa hiện dần thật sự trên app thật

**Mã PBI**: R-09
**Hạng mục lộ trình**: R-09

## Vấn đề

R-04 đã nối event `chat:stream-chunk`/`chat:stream-done` và `useChat.ts` cộng dồn nội dung
vào bong bóng assistant tạm, nhưng người dùng xác nhận trên app thật (LM Studio local) câu trả
lời vẫn hiện trọn vẹn một lần, không thấy hiện dần.

## Kịch bản người dùng

Người dùng hỏi 1 câu có câu trả lời dài trong khung Hỏi đáp (model LM Studio local kết nối
qua `S-02..S-05`). Trong lúc chờ, họ mong thấy chữ xuất hiện nối tiếp từng đoạn — giống trải
nghiệm ChatGPT/Claude — thay vì màn hình đứng yên rồi bật ra toàn bộ câu trả lời cùng lúc.

## Nguyên nhân thật (điều tra bằng đọc code, không có LM Studio thật trong môi trường cloud)

Đã đọc cả 2 phía theo đúng gợi ý trong mô tả hạng mục:

- **BE (Go) — `app/core/internal/llm/llm.go` `ChatStream`**: đọc response SSE bằng
  `bufio.NewScanner(resp.Body)` theo từng dòng, gọi `onChunk(delta)` ngay khi gặp mỗi dòng
  `data: {...}` hợp lệ — **không** đọc hết body rồi mới emit. `app/core/app.go` `SendMessage`
  gọi `runtime.EventsEmit(...)` ngay trong callback `onChunk`, đồng bộ, không gom lại. ⇒ BE phát
  event đúng thời điểm nhận được từng chunk, không phải nguyên nhân.
- **FE (Vue) — `app/ui/src/composables/useChat.ts`**: đây là nguyên nhân thật. Bong bóng
  assistant tạm từng được giữ qua một **biến closure trỏ tới object thường**
  (`let streamingMessage: ChatMessage | null = null`), object này được `push` vào mảng reactive
  `messages.value`, nhưng khi nhận chunk, code mutate trực tiếp lên **biến closure đó**
  (`streamingMessage.content += payload.delta`) — không phải qua
  `messages.value[index].content`. Trong Vue 3, một mảng/object được bọc `reactive()` qua `ref()`
  chỉ kích hoạt theo dõi/kích hoạt (track/trigger) khi đọc/ghi **qua chính proxy reactive**
  (ví dụ `messages.value[i].content = ...`); mutate trực tiếp lên tham chiếu object thường tách
  rời (dù cùng dữ liệu bên dưới) **không đi qua proxy**, nên Vue không biết có thay đổi và không
  lên lịch re-render. Giá trị `content` trong bộ nhớ vẫn đúng (cộng dồn đủ), chỉ là UI không được
  thông báo để vẽ lại theo từng chunk — khớp đúng mô tả "đo bằng log/timestamp thì event đến rải
  rác, nhưng mắt thường thấy hiện trọn vẹn một lần": DOM chỉ thực sự vẽ lại khi `doSend` thay hẳn
  phần tử mảng bằng `reply.message` lúc `SendMessage` resolve (một thao tác `splice` đi qua proxy,
  kích hoạt đúng 1 lần).

## Yêu cầu chức năng

- FR-1: Khi model đang sinh câu trả lời, mỗi đoạn (`chat:stream-chunk`) nhận được phải khiến
  giao diện vẽ lại ngay (không chờ tới khi toàn bộ câu trả lời xong).
- FR-2: Hành vi cuối cùng (nội dung đầy đủ, lưu lịch sử, context-usage) giữ nguyên như hiện tại
  — không đổi hợp đồng IPC/event.

## Tiêu chí thành công

- Mở khung chat, hỏi 1 câu có câu trả lời dài (LM Studio local) → chữ xuất hiện nối tiếp từng
  đoạn trong lúc chờ, không bật ra trọn vẹn một lần khi xong (quan sát thật, ghi ở
  `evidence/`).
- Test tự động (mount component thật, không chỉ đọc giá trị `.value`) chứng minh DOM cập nhật
  ngay sau mỗi `chat:stream-chunk`, trước khi `SendMessage` resolve.
- Không có hồi quy: toàn bộ test hiện có của `useChat.spec.ts` và các view liên quan vẫn qua.

## Giả định

- Không có LM Studio thật / display thật trong môi trường cloud này (ghi rõ trong mô tả hạng
  mục) → "quan sát bằng mắt" được thay bằng mount Vue component thật trong Vitest và đọc DOM sau
  từng sự kiện, đo đúng việc re-render có xảy ra theo từng chunk hay không — tương đương bằng
  chứng "log/đo đạc" được yêu cầu, chỉ khác là đo ở tầng DOM thay vì tầng network timestamp (BE
  đã đọc code xác nhận đúng là emit rải rác theo thời gian thực, không cần đo lại bằng log vì
  code review đã đủ chứng minh).

## Ngoài phạm vi

- Không đổi cách BE đọc SSE (đã đúng).
- Không đổi hợp đồng event/type `ChatStreamChunkEvent`/`ChatStreamDoneEvent`.
- Không xử lý UI vỡ bố cục khi hội thoại dài (đó là `R-10`, hạng mục khác).
