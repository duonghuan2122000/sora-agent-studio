// Package events là hợp đồng event khung dùng chung giữa Core (Go) và UI (Vue).
//
// Quy ước khi thêm hằng số event mới:
//  1. Tên hằng số Go dùng PascalCase (vd: ConversationCreated).
//  2. Giá trị chuỗi dùng dạng "domain:action" (vd: "conversation:created") để tránh đụng tên
//     khi số lượng event tăng lên.
//  3. Không hard-code chuỗi tên event ở nơi gọi EventsEmit/EventsOn — luôn dùng hằng số ở đây.
//  4. Mỗi hằng số thêm ở file này PHẢI thêm hằng số tương ứng (cùng giá trị chuỗi) ở
//     app/ui/src/shared/events.ts, đặt tên theo UPPER_SNAKE_CASE.
package events

// ExampleEvent là hằng số ví dụ minh hoạ quy ước trên — không dùng trong code thật.
const ExampleEvent = "example:event"

// FileParsingStarted phát khi App.UploadFile bắt đầu đọc nội dung một file (F-05).
const FileParsingStarted = "file:parsing-started"

// FileParsingDone phát khi App.UploadFile đọc nội dung file xong (thành công hoặc lỗi, F-05).
const FileParsingDone = "file:parsing-done"

// ChatProcessingStep phát từng mốc xử lý thật trong App.SendMessage khi câu hỏi có chọn
// file làm ngữ cảnh (fileID != 0, A-05) — payload types.ProcessingStepEvent. Không phát
// gì khi không chọn file (chat tự do, giữ nguyên hành vi cũ).
const ChatProcessingStep = "chat:processing-step"

// ChatStreamChunk phát mỗi khi App.SendMessage nhận được 1 đoạn nội dung mới từ model
// trong lúc model đang sinh câu trả lời (R-04) — payload types.ChatStreamChunkEvent.
const ChatStreamChunk = "chat:stream-chunk"

// ChatStreamDone phát đúng 1 lần ngay trước khi App.SendMessage trả về thành công (R-04)
// — payload types.ChatStreamDoneEvent, Reply giống hệt giá trị SendMessage trả về.
const ChatStreamDone = "chat:stream-done"
