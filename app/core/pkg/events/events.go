// Package events định nghĩa hằng số tên event dùng cho runtime.EventsEmit (Go) /
// EventsOn (Vue) giữa Core và UI. Đây là hợp đồng IPC duy nhất cho event — không
// hard-code chuỗi tên event ở nơi khác.
//
// Quy ước thêm hằng số mới:
//  1. Đặt tên hằng số dạng EventXxxYyy (PascalCase, tiền tố "Event").
//  2. Giá trị chuỗi dạng "domain:action" (snake/kebab theo domain, action là động từ
//     quá khứ hoặc trạng thái, ví dụ "file:converted", "chat:message-streamed").
//  3. Thêm hằng số tương ứng cùng giá trị chuỗi vào app/ui/src/shared/events.ts
//     (cùng lúc, cùng PR) — hai file này phải luôn khớp giá trị chuỗi.
//  4. Khi emit/listen event, luôn import hằng số từ file này, không viết literal
//     string trực tiếp tại nơi gọi.
package events

// EventExample là hằng số ví dụ cho khung hợp đồng event — xoá/thay thế khi có
// event nghiệp vụ thật đầu tiên dùng tới.
const EventExample = "example:event"
