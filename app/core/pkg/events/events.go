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
