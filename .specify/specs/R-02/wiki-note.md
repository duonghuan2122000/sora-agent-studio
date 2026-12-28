# Wiki note: R-02 — Chọn kết nối thật ở header Hỏi đáp

- **Đã làm**: Dropdown chọn model ở header màn Hỏi đáp (`app/ui/src/views/HoiDapView.vue`) đổi từ mảng `modelOptions` mock (3 model cố định) sang danh sách kết nối thật, tái dùng composable có sẵn `useConnections()` (`app/ui/src/composables/useConnections.ts`, không sửa composable). Chọn 1 kết nối trong dropdown gọi `setDefault(id)` → `SetDefaultConnection(id)` thật, dropdown tự đồng bộ lại mặc định mới nhờ `useConnections.setDefault` đã tự `refresh()`.
- **File code chính**: `app/ui/src/views/HoiDapView.vue` (duy nhất bị sửa logic); test cập nhật/thêm trong `app/ui/src/views/HoiDapView.spec.ts`.
- **Quyết định/quy tắc mới**:
  - `defaultConnectionId` = id của connection có `isDefault === true` trong danh sách trả về từ `ListConnections()`, dùng làm `model-value` ban đầu của dropdown (không hard-code).
  - Gọi `refresh()` trong `onMounted` của `HoiDapView` để đảm bảo mở lại app luôn lấy đúng mặc định hiện tại từ BE (không giữ state cũ).
  - Trường hợp chưa có kết nối nào: dropdown rỗng (không `<option>`), chấp nhận là hành vi hợp lý, không làm thêm UI riêng (ngoài phạm vi 2 giờ).
- **Phát hiện khi làm** (không thuộc phạm vi, không sửa): test `HoiDapView.spec.ts` có 1 case pre-existing fail (`hiện panel "Chỉ số nổi bật" khi bấm link trong câu trả lời`, lỗi `Cannot call trigger on an empty DOMWrapper`) — xác nhận đã tồn tại trước R-02 bằng cách thử lại trên code trước khi sửa.
- **Trang wiki nên cập nhật**: `wiki/pages/nghiep-vu-cot-loi.md` (mục Hỏi đáp — dropdown model nay là dữ liệu thật) và `wiki/pages/lo-trinh-va-lan.md` (R-02 chuyển trạng thái, theo ghi chú 2026-12-28 trong `docs/lo-trinh.md` mục phản hồi người dùng).
