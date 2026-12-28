# Kế hoạch triển khai: Streaming câu trả lời AI

**Mã PBI**: R-04
**Liên kết spec**: .specify/specs/R-04/spec.md
**Ngày tạo**: 2026-12-28

## Ngữ cảnh kỹ thuật

- Ngôn ngữ / Runtime: Go 1.x (core, Wails), TypeScript/Vue 3 (ui)
- Framework / Thư viện chính: Wails v2 runtime event (`runtime.EventsEmit` / `EventsOn`), net/http SSE parsing tự viết (không thêm dependency ngoài)
- Lưu trữ dữ liệu: SQLite (không đổi — vẫn qua `history.SaveMessage` sau khi stream xong)
- Kiểm thử: `go test ./...` (core), `vitest run` (ui, mock IPC + mock wailsjs runtime)
- Nền tảng triển khai: Desktop Wails — build/test trong môi trường cloud chỉ trên Linux (`xvfb-run wails dev`/`wails build`)
- Ràng buộc hiệu năng: không yêu cầu đặc biệt ngoài UX "hiện dần", không cần benchmark
- Ràng buộc khác: không đổi signature IPC `SendMessage(conversationID, content, fileID) (ChatReply, error)` — vẫn trả `ChatReply` đầy đủ khi hoàn tất, chỉ thêm việc core emit event trong lúc hàm đang chạy

## Kiểm tra theo hiến pháp dự án

Không có `.specify/memory/constitution.md` trong repo — áp dụng trực tiếp nguyên tắc ở `CLAUDE.md`:

| Nguyên tắc | Tuân thủ? | Ghi chú |
|---|---|---|
| Core/UI tách qua IPC, event dùng hằng số tập trung | ✅ | Thêm `ChatStreamChunk`/`ChatStreamDone` vào `events.go` ↔ `events.ts`, không hard-code chuỗi |
| Type/struct dùng chung định nghĩa một chỗ | ✅ | Payload chunk là struct mới `ChatStreamChunkEvent` trong `types.go`/`types.ts`; `ChatStreamDone` dùng lại `ChatReply` sẵn có |
| UI component tự build, SCSS BEM `sora-*` | ✅ | Không cần component UI mới — chỉ sửa composable `useChat.ts`, bong bóng chat hiện có đã render theo `messages` reactive |
| SQLite là DB cục bộ duy nhất, không đổi hành vi lưu | ✅ | Lưu DB vẫn qua `history.SaveMessage` sau khi nội dung đầy đủ đã có — y hệt luồng cũ, chỉ dời thời điểm hiển thị ở FE |
| Mỗi làn sở hữu file riêng, hạn chế xung đột | ✅ | Hạng mục BE+FE chạm `app/core/internal/llm/llm.go`, `app/core/app.go`, `app/core/pkg/events/events.go`, `app/core/pkg/types/types.go` (BE) và `app/ui/src/shared/events.ts`, `app/ui/src/shared/types.ts`, `app/ui/src/composables/useChat.ts` (FE) — đúng các file đã liệt kê sẵn trong lo-trinh.md mục 1 cho làn R |

Không có vi phạm cần ngoại lệ.

## Giai đoạn 0 — Kết quả nghiên cứu

Xem chi tiết tại `research.md`.

## Giai đoạn 1 — Thiết kế

- Mô hình dữ liệu: xem `data-model.md` — không có bảng DB mới, chỉ thêm 1 kiểu dữ liệu sự kiện tạm thời (không lưu DB)
- Hợp đồng giao diện: xem `contracts/events.md` — hợp đồng event stream BE→FE
- Kịch bản khởi động nhanh: xem `quickstart.md`

## Cấu trúc dự án dự kiến

```
app/core/internal/llm/llm.go          # thêm hàm ChatStream (SSE), giữ Chat (non-stream) để các nơi khác dùng nếu cần
app/core/app.go                       # SendMessage dùng llm.ChatStream, emit ChatStreamChunk mỗi đoạn + ChatStreamDone khi xong
app/core/pkg/events/events.go         # thêm ChatStreamChunk, ChatStreamDone
app/core/pkg/types/types.go           # thêm ChatStreamChunkEvent{ConversationID, Delta}, ChatStreamDoneEvent{ConversationID, Reply ChatReply}
app/ui/src/shared/events.ts           # thêm CHAT_STREAM_CHUNK, CHAT_STREAM_DONE
app/ui/src/shared/types.ts            # thêm ChatStreamChunkEvent, ChatStreamDoneEvent
app/ui/src/composables/useChat.ts     # doSend: đăng ký EventsOn CHAT_STREAM_CHUNK để nối dần vào bong bóng assistant tạm, EventsOn CHAT_STREAM_DONE (hoặc dùng luôn kết quả SendMessage trả về) để chốt message cuối + contextUsage, hủy đăng ký khi xong/lỗi
```

## Rủi ro & ngoại lệ có lý do

- **Rủi ro**: nhiều lượt chat chạy đồng thời (không nên xảy ra vì FE chặn gửi mới khi đang chờ) có thể làm FE nối nhầm chunk vào message khác → giảm thiểu bằng cách payload luôn kèm `conversationId`, FE chỉ cập nhật nếu khớp `conversationId` đang chờ.
- **Rủi ro**: provider không hỗ trợ `stream: true` hoặc trả lỗi parse SSE → `llm.ChatStream` trả error ngay, `SendMessage` trả error như luồng cũ (không emit `ChatStreamDone` thành công), FE hiển thị lỗi qua `classifyChatError` sẵn có.
- Không có ngoại lệ vi phạm nguyên tắc dự án cần biện minh.
