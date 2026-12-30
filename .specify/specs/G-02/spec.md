# Đặc tả tính năng: Ẩn "Lịch sử hội thoại" ở các màn khác Hỏi đáp

**Mã PBI**: G-02
**Hạng mục lộ trình**: G-02
**Ngày tạo**: 2026-12-30
**Trạng thái**: Nháp

## Mô tả tổng quan

Sau `R-15`, khối "Lịch sử hội thoại" được gom lên sidebar chung của `AppShell.vue` và hiện xuyên suốt mọi màn, kể cả màn Cài đặt — không đúng ý đồ ban đầu. Tính năng này ẩn hẳn khối "Lịch sử hội thoại" khi không ở màn Hỏi đáp (`/hoi-dap`), chỉ hiện khi đang ở đúng màn đó.

## Kịch bản & luồng người dùng

### Luồng chính

Given người dùng đang ở màn Cài đặt (`/cai-dat`),
When họ nhìn vào sidebar chung bên trái,
Then họ không thấy khối "Lịch sử hội thoại" (cả tiêu đề mục lẫn danh sách hội thoại).

### Kịch bản chấp nhận

1. Mở app ở màn Hỏi đáp → sidebar chung hiện đúng khối "Lịch sử hội thoại" với danh sách hội thoại như trước.
2. Chuyển sang màn Cài đặt → khối "Lịch sử hội thoại" (tiêu đề mục + danh sách) biến mất hoàn toàn khỏi sidebar (ẩn hẳn, không chỉ ẩn bằng CSS/`display:none`).
3. Từ màn Cài đặt quay lại Hỏi đáp → khối "Lịch sử hội thoại" hiện lại đúng như trước, đúng danh sách hội thoại, đúng mục đang active.

### Trường hợp biên

- Dữ liệu lịch sử hội thoại (`historyItems`, `activeConversationId`) vẫn được tải/giữ nguyên trạng thái dù khối bị ẩn — không tải lại từ đầu khi quay lại Hỏi đáp.
- Khối "File trong phiên này" (G-01, cũng điều kiện theo route `/hoi-dap`) không bị ảnh hưởng bởi thay đổi này — vẫn hoạt động độc lập.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI chỉ hiện khối "Lịch sử hội thoại" (tiêu đề mục + danh sách) trong sidebar chung khi route hiện tại là `/hoi-dap`.
- **FR-002**: Hệ thống PHẢI ẩn hẳn khối này khỏi cây DOM (không render) khi ở màn khác, không chỉ ẩn bằng CSS.
- **FR-003**: Hệ thống PHẢI giữ nguyên toàn bộ hành vi hiện có của "Lịch sử hội thoại" khi ở màn Hỏi đáp: danh sách, mục đang active, bấm để mở hội thoại.
- **FR-004**: Hệ thống KHÔNG được thay đổi logic `useConversationHistory` (tải dữ liệu, chọn hội thoại active) — chỉ thay đổi điều kiện hiển thị.

## Tiêu chí thành công

- **SC-001**: Mở màn Cài đặt → không còn thấy khối "Lịch sử hội thoại" trong sidebar.
- **SC-002**: Quay lại Hỏi đáp → khối hiện lại đúng như cũ, không mất dữ liệu hay trạng thái active.
- **SC-003**: Bộ test tự động (`vitest run`) qua, có test xác nhận khối ẩn/hiện đúng theo route.

## Giả định

- Dùng chung điều kiện route `isHoiDap` (computed `router.currentRoute.value.path === '/hoi-dap'`) đã có sẵn trong `AppShell.vue` từ `G-01` (dùng để ẩn/hiện khối "File trong phiên này") — áp dụng tương tự cho khối "Lịch sử hội thoại", không cần computed mới.
- Test hiện tại `AppShell.spec.ts` có bài test "R-15: hiện danh sách lịch sử hội thoại ở menu chính kể cả khi đang ở màn Cài đặt" xác nhận hành vi **cũ** (hiện ở mọi màn) — bài test này phải được cập nhật để phản ánh đúng hành vi mới (ẩn ở Cài đặt), đây là thay đổi hành vi có chủ đích theo yêu cầu người dùng, không phải hồi quy.

## Ngoài phạm vi

- Không sửa `useConversationHistory.ts` (logic tải/chọn hội thoại).
- Không sửa khối "File trong phiên này" (G-01) hay layout màn Cài đặt (thuộc `G-03`).
