/**
 * Hằng số tên event dùng cho EventsOn (Vue) / runtime.EventsEmit (Go) giữa Core
 * và UI. Đây là hợp đồng IPC duy nhất cho event — không hard-code chuỗi tên
 * event ở nơi khác.
 *
 * Quy ước thêm hằng số mới:
 * 1. Đặt key dạng camelCase, mô tả rõ domain+action.
 * 2. Giá trị chuỗi dạng "domain:action", PHẢI khớp y hệt hằng số tương ứng ở
 *    app/core/pkg/events/events.go (thêm cùng lúc, cùng PR).
 * 3. Khi emit/listen event, luôn import từ object này, không viết literal
 *    string trực tiếp tại nơi gọi.
 */
export const Events = {
  /** Ví dụ cho khung hợp đồng event — xoá/thay thế khi có event nghiệp vụ thật đầu tiên. */
  Example: "example:event",
} as const;
