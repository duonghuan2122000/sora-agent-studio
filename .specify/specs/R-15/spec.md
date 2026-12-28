# Đặc tả tính năng: Gom "Lịch sử hội thoại" lên cấp menu chính (AppShell)

**Mã PBI**: R-15
**Hạng mục lộ trình**: R-15
**Ngày tạo**: 2026-12-28
**Trạng thái**: Nháp

## Mô tả tổng quan

Sidebar "Lịch sử hội thoại" (cùng nút "Phiên hỏi đáp mới") hiện chỉ nằm bên trong `HoiDapView.vue`
(view "Hỏi đáp"), tách biệt khỏi nav chính `AppShell` (Hỏi đáp/Cài đặt). Khi chuyển sang "Cài đặt",
toàn bộ khối này biến mất vì nó thuộc về component của view Hỏi đáp, không thuộc khung app. Dẫn
chứng (`.specify/specs/R-15/evidence/`):

- `prototype-sidebar.webp` — prototype gốc: nhóm `ĐIỀU HƯỚNG` (Hỏi đáp/Plugin/Cài đặt) +
  `FILE TRONG PHIÊN NÀY` + `LỊCH SỬ HỘI THOẠI` nằm chung một cột sidebar duy nhất, ngụ ý sidebar
  này thuộc về khung app (tương đương `AppShell`), không riêng của view Hỏi đáp.
- `app-thuc-te-sidebar.png` — chụp app thật hiện tại: cấu trúc sidebar tương tự (nav + file + lịch
  sử) nhưng đang nằm trong `HoiDapView.vue`, nên khi chuyển sang "Cài đặt" thì khối
  "FILE TRONG PHIÊN NÀY"/"LỊCH SỬ HỘI THOẠI" biến mất theo, chỉ còn 2 mục nav. Ảnh này còn lộ 1 lỗi
  phụ không thuộc phạm vi R-15 (tiêu đề hội thoại hiện "hi" thay vì câu hỏi đầu) — không xử lý ở đây.

Cần gom "Lịch sử hội thoại" + nút "Phiên hỏi đáp mới" lên cùng cấp `AppShell`, để luôn thấy/truy
cập được dù đang ở màn nào. Phần "File trong phiên này" giữ nguyên trong `HoiDapView.vue` vì chỉ có
ý nghĩa trong ngữ cảnh 1 phiên hỏi đáp đang mở.

## Kịch bản & luồng người dùng

### Luồng chính
Given người dùng mở app ở màn "Cài đặt",
When nhìn vào khu vực menu chính (AppShell),
Then vẫn thấy/truy cập được danh sách lịch sử hội thoại — không cần mở lại màn "Hỏi đáp" mới thấy.

Given đang ở màn bất kỳ (kể cả "Cài đặt"),
When bấm 1 mục lịch sử hội thoại ở khu vực menu chính,
Then app chuyển đúng sang màn "Hỏi đáp" và mở đúng hội thoại tương ứng (tải đúng tin nhắn).

Given đang ở màn bất kỳ,
When bấm "Phiên hỏi đáp mới" ở khu vực menu chính,
Then app chuyển sang màn "Hỏi đáp" với khung chat trống, không xoá hội thoại cũ (hành vi R-01 giữ
nguyên).

### Trường hợp biên
- Đang ở màn "Hỏi đáp", bấm 1 mục lịch sử khác → vẫn mở đúng hội thoại đó như trước (R-01), không
  cần điều hướng vì đã ở đúng route.
- Gửi câu hỏi đầu tiên của 1 phiên mới → mục mới xuất hiện trong danh sách lịch sử sau khi có
  `conversationId` thật (hành vi R-01 giữ nguyên, danh sách giờ hiển thị ở AppShell).

## Yêu cầu chức năng

- **FR-001**: `AppShell` PHẢI hiển thị danh sách "Lịch sử hội thoại" và nút "Phiên hỏi đáp mới" ở
  khu vực menu chính, hiển thị dù đang ở route nào (`/hoi-dap` hoặc `/cai-dat`).
- **FR-002**: Bấm 1 mục lịch sử từ `AppShell` khi đang không ở `/hoi-dap` PHẢI điều hướng sang
  `/hoi-dap` và mở đúng hội thoại tương ứng (gọi đúng `GetConversation(id)`, giữ hành vi R-01).
- **FR-003**: Bấm "Phiên hỏi đáp mới" từ `AppShell` PHẢI điều hướng sang `/hoi-dap` (nếu chưa ở đó)
  và đưa khung chat về trạng thái trống, không xoá hội thoại cũ (giữ nguyên hành vi R-01).
- **FR-004**: `HoiDapView.vue` không còn tự vẽ "Lịch sử hội thoại"/nút "Phiên hỏi đáp mới" trong
  sidebar của nó — chỉ còn giữ "File trong phiên này".
- **FR-005**: Không đổi IPC/BE — vẫn dùng `ListConversations`, `GetConversation`, hành vi
  `useChat.ts` (`loadConversation`, `reset`) y nguyên.

## Tiêu chí thành công

- **SC-001**: Mở app ở màn "Cài đặt" → `AppShell` vẫn render đủ danh sách lịch sử hội thoại thật
  (không rỗng nếu có hội thoại đã lưu).
- **SC-002**: Bấm 1 mục lịch sử từ màn "Cài đặt" → route chuyển sang `/hoi-dap` và `GetConversation`
  được gọi đúng `id` của mục đó, tin nhắn hiển thị đúng trong khung chat.
- **SC-003**: Bấm "Phiên hỏi đáp mới" từ màn "Cài đặt" → route chuyển sang `/hoi-dap`, khung chat
  trống.
- **SC-004**: Hành vi R-01 (mở hội thoại từ sidebar, "Phiên hỏi đáp mới" không xoá hội thoại cũ,
  mục mới xuất hiện sau khi có `conversationId` thật) vẫn đúng khi đang ở `/hoi-dap`.

## Giả định

- Dự án chưa dùng Pinia (CLAUDE.md/`kien-truc-ky-thuat`) — dùng 1 composable singleton
  (module-level ref) `useConversationHistory` làm state dùng chung giữa `AppShell.vue` và
  `HoiDapView.vue`, thay vì thêm store mới.
- Không cần route/query param riêng — composable giữ `pendingConversationId`/`pendingNonce` để
  `HoiDapView` tự mở đúng hội thoại khi được điều hướng tới hoặc khi đã mở sẵn.

## Ngoài phạm vi

- Không xử lý lỗi tiêu đề hội thoại hiện "hi" (ghi chú trong dòng lộ trình R-15) — tách hạng mục
  riêng nếu người dùng xác nhận là lỗi thật.
- Không di chuyển "File trong phiên này" ra khỏi `HoiDapView.vue`.
- Không đổi IPC/API, không đổi schema SQLite.
