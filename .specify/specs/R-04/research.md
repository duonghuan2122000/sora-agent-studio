# Nghiên cứu: R-04 Streaming câu trả lời AI

## Quyết định: cơ chế truyền chunk BE→FE

- **Quyết định**: dùng Wails runtime event (`runtime.EventsEmit` ở Go, `EventsOn` ở wailsjs) — cùng pattern đã dùng ở `FileParsingStarted`/`FileParsingDone` (F-05) và `ChatProcessingStep` (A-05). Giữ nguyên signature IPC `SendMessage` (vẫn trả `ChatReply` khi hoàn tất) — chỉ thêm việc core emit `ChatStreamChunk` nhiều lần trong lúc hàm đang chạy.
- **Lý do**: nhất quán với hạ tầng event đã có, không cần cơ chế mới (WebSocket riêng, long-poll...); không phá vỡ hợp đồng IPC cũ nên `retry()`/`classifyChatError` (X-02) và các nơi gọi `SendMessage` khác không cần đổi.
- **Phương án khác đã xem xét**: đổi `SendMessage` trả về ngay một "stream handle" rồi FE tự poll — phức tạp hơn, phải đổi signature IPC, không cần thiết vì Wails binding gọi Go method đồng bộ vẫn chạy xong và trả kết quả bình thường trong lúc event vẫn phát được qua `a.ctx`.

## Quyết định: giao thức gọi model (SSE)

- **Quyết định**: thêm hàm `llm.ChatStream(conn, messages, onChunk func(delta string))` gửi request với `stream: true`, đọc response theo dòng, nhận diện tiền tố `data: `, bỏ qua dòng rỗng/`data: [DONE]`, parse JSON mỗi chunk lấy `choices[0].delta.content`, gọi `onChunk` cho mỗi delta không rỗng, cộng dồn toàn bộ thành `Content` cuối cùng trả về giống `ChatResult` hiện có (giữ `UsageTokens` nếu provider có trả trong chunk cuối cùng — một số provider gửi `usage` ở object cuối trước `[DONE]`; nếu không có, giữ hành vi ước lượng như cũ).
- **Lý do**: đây là chuẩn OpenAI-compatible phổ biến nhất, không cần thư viện SSE ngoài — parser dòng đơn giản bằng `bufio.Scanner` là đủ.
- **Phương án khác đã xem xét**: dùng thư viện SSE client bên thứ ba — không cần thiết, thêm dependency cho một parser vài chục dòng.

## Quyết định: FE hiển thị dần

- **Quyết định**: `useChat.ts` khi gọi `doSend` sẽ: (1) thêm ngay một message assistant tạm rỗng vào `messages` (id tạm, đánh dấu đang stream), (2) đăng ký `EventsOn(CHAT_STREAM_CHUNK, ...)` nối `delta` vào content của message tạm đó nếu `conversationId` khớp, (3) gọi `SendMessage` (IPC) song song/chờ kết quả — khi `SendMessage` trả về `ChatReply` thành công, thay message tạm bằng `reply.message` thật (đúng `id` DB) + cập nhật `contextUsage`, hủy đăng ký event; khi lỗi, xử lý qua `classifyChatError`/`retry()` sẵn có, xoá message tạm hoặc đánh dấu lỗi như luồng hiện tại.
- **Lý do**: không cần đợi riêng một event "done" để lấy dữ liệu cuối — `SendMessage` đã luôn trả `ChatReply` đầy đủ lúc hoàn tất (giữ đúng constraint "không đổi signature IPC"). Vẫn thêm hằng số `ChatStreamDone` theo gợi ý hợp đồng (đồng bộ ở core), nhưng FE có thể không bắt buộc phải lắng nghe nó nếu dùng trực tiếp kết quả trả về của lời gọi `SendMessage` — quyết định cụ thể: **FE dùng kết quả trả về của SendMessage làm nguồn chốt cuối cùng** (đơn giản hơn, tránh 2 nguồn sự thật), `ChatStreamDone` vẫn được core emit để hợp đồng đầy đủ/đối xứng và dự phòng cho nhu cầu khác sau này (ví dụ nhiều tab cùng theo dõi 1 phiên), nhưng `useChat.ts` không bắt buộc phải xử lý nó ở bản tối thiểu này.
- **Phương án khác đã xem xét**: chỉ dựa vào `ChatStreamDone` và bỏ qua giá trị trả về của `SendMessage` — vẫn đúng nhưng thêm một đường race-condition (event đến trước/sau khi promise resolve) không cần thiết khi đã có giá trị trả về trực tiếp.

## Điểm không còn `NEEDS CLARIFICATION`

Không còn điểm nào cần làm rõ — toàn bộ quyết định dựa trên pattern có sẵn trong code (F-05, A-05, X-02) và chuẩn OpenAI streaming phổ biến.
