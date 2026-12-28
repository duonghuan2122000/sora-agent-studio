# Hợp đồng event: R-04 Streaming câu trả lời AI

Event mới, đi theo quy ước có sẵn ở `app/core/pkg/events/events.go` ↔ `app/ui/src/shared/events.ts`.

| Hằng số Go | Hằng số TS | Giá trị chuỗi | Payload | Khi nào phát |
|---|---|---|---|---|
| `ChatStreamChunk` | `CHAT_STREAM_CHUNK` | `chat:stream-chunk` | `types.ChatStreamChunkEvent` | Mỗi khi `SendMessage` nhận được 1 đoạn (`delta`) mới từ model qua `llm.ChatStream`, trong lúc model đang sinh câu trả lời. Có thể phát 0 lần nếu provider trả toàn bộ trong 1 chunk duy nhất. |
| `ChatStreamDone` | `CHAT_STREAM_DONE` | `chat:stream-done` | `types.ChatStreamDoneEvent` | Đúng 1 lần, ngay trước khi `SendMessage` trả về thành công (`ChatReply` đã lưu DB, đã tính `contextUsage`). Không phát khi `SendMessage` lỗi. |

## Quy tắc

- Cả hai event chỉ phát khi `a.ctx != nil` (giống `emitProcessingStep` hiện có) — không làm gì trong test không chạy qua Wails runtime thật.
- `conversationId` trong cả hai event PHẢI là ID phiên hội thoại thật (giống `userMsg.ConversationID`/`detail.ID` dùng trong `SendMessage`), để FE lọc đúng bong bóng chat đang chờ nếu có nhiều phiên.
- `SendMessage` vẫn giữ nguyên signature `(conversationID int64, content string, fileID int64) (types.ChatReply, error)` — các event trên là kênh phụ để FE hiển thị dần, không thay thế giá trị trả về của IPC.
- FE (bản tối thiểu của R-04) bắt buộc lắng nghe `CHAT_STREAM_CHUNK` để hiện dần; có thể bỏ qua `CHAT_STREAM_DONE` và dùng trực tiếp kết quả `await SendMessage(...)` để chốt message cuối + `contextUsage` (xem `research.md`), miễn là hủy đăng ký `CHAT_STREAM_CHUNK` ngay sau khi `SendMessage` resolve (thành công hoặc lỗi) để không rò rỉ listener giữa các lượt chat.
