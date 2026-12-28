# Mô hình dữ liệu: R-04 Streaming câu trả lời AI

Không có bảng SQLite mới — lịch sử hội thoại vẫn lưu qua `Message`/`ChatReply` đã có (M-07/M-08/X-01), không đổi schema.

Chỉ thêm kiểu dữ liệu sự kiện tạm thời (không lưu DB), dùng chung giữa `app/core/pkg/types/types.go` và `app/ui/src/shared/types.ts`:

## `ChatStreamChunkEvent`

| Trường | Kiểu | Mô tả |
|---|---|---|
| `conversationId` | `int64` / `number` | ID phiên hội thoại đang nhận câu trả lời, để FE khớp đúng bong bóng chat đang chờ |
| `delta` | `string` | Đoạn nội dung mới nhận được từ model trong chunk này (nối thêm vào nội dung đã có, không phải toàn bộ nội dung tính tới thời điểm hiện tại) |

## `ChatStreamDoneEvent`

| Trường | Kiểu | Mô tả |
|---|---|---|
| `conversationId` | `int64` / `number` | ID phiên hội thoại vừa stream xong |
| `reply` | `ChatReply` (đã có) | Kết quả cuối cùng — giống hệt giá trị `SendMessage` trả về qua IPC khi thành công |

Không có trạng thái/transition phức tạp: 0 hoặc nhiều `ChatStreamChunk` trong lúc `SendMessage` đang chạy, kết thúc bằng đúng 1 `ChatStreamDone` (khi thành công) hoặc không emit gì thêm và `SendMessage` trả `error` (khi lỗi) — FE xử lý lỗi qua giá trị trả về của IPC như luồng hiện tại, không dựa vào event cho trường hợp lỗi.
