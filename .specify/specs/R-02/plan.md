# Kế hoạch triển khai: R-02 — Chọn kết nối thật ở header Hỏi đáp

**File sẽ sửa**: `app/ui/src/views/HoiDapView.vue` (duy nhất; FE only, không đụng BE/IPC/events).

## Quyết định kỹ thuật chính

- Dùng lại composable có sẵn `useConnections()` (`app/ui/src/composables/useConnections.ts`) — đã có `connections`, `refresh()`, `setDefault(id)`; không viết logic gọi `ListConnections`/`SetDefaultConnection` mới.
- Xoá mảng `modelOptions` mock; thay bằng `computed` map `connections.value` → `{ value: String(c.id), label: c.name }` (kiểu `SoraSelectOption`).
- `model-value` của `sora-select` lấy từ connection đang `isDefault === true` (computed `defaultConnectionId`), không hard-code `'claude-sonnet'`.
- Gắn `@update:modelValue` gọi `setDefault(Number(id))` — hàm này đã tự `refresh()` sau khi set, nên dropdown tự đồng bộ lại đúng mặc định mới mà không cần code thêm.
- Gọi `refresh()` trong `onMounted` để tải danh sách khi vào trang (thoả SC-003: mở lại app → đúng mặc định hiện tại, vì dữ liệu lấy từ BE mỗi lần mount, không giữ state cũ trong bộ nhớ).
- Không có kết nối nào → `options` rỗng, `sora-select` tự hiển thị select rỗng (không có `<option>`) — chấp nhận được theo giả định trong spec, không thêm UI riêng cho trường hợp này (out of scope, tránh phình phạm vi).

## Điểm rủi ro / BR liên quan

- BR liên quan: mục 3.1 Hỏi đáp (`docs/nghiep-vu.md`) — chat dùng kết nối cấu hình sẵn; `SendMessage` BE dùng `connections.GetDefault()` nên không cần truyền id kết nối qua IPC khi gửi câu hỏi, chỉ cần `setDefault` trước đó (đã đúng theo ghi chú kỹ thuật trong lo-trinh.md).
- Rủi ro: nếu `setDefault` lỗi (BE down), `useConnections.setDefault` hiện không throw ra ngoài để UI bắt — chấp nhận rủi ro nhỏ này trong phạm vi 2 giờ, không sửa composable dùng chung (có thể ảnh hưởng tab Cài đặt/S-03) trừ khi test phát hiện vỡ tiêu chí xong.
