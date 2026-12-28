# Wiki note — R-15

Đã làm: gom UI "Lịch sử hội thoại" + nút "Phiên hỏi đáp mới" từ `HoiDapView.vue` lên
`AppShell.vue` (cấp menu chính Hỏi đáp/Cài đặt), để luôn thấy/truy cập được dù đang ở màn nào.
"File trong phiên này" giữ nguyên trong `HoiDapView.vue`.

File code chính:
- Mới: `app/ui/src/composables/useConversationHistory.ts` — composable singleton (module-level
  ref) giữ `historyItems`, `activeConversationId`, `pendingConversationId`/`pendingNonce`
  (hội thoại cần mở), `newSessionNonce` (yêu cầu phiên mới); `loadHistory/openFromHistory/
  requestNewSession`; `resetConversationHistory()` chỉ dùng trong test.
- Sửa: `app/ui/src/components/AppShell.vue` (thêm UI lịch sử + nút mới, điều hướng sang
  `/hoi-dap`), `app/ui/src/views/HoiDapView.vue` (bỏ UI lịch sử cũ, tiêu thụ pending qua
  composable, không đổi `useChat.ts`/IPC).

Quyết định/quy tắc mới:
- Dự án chưa có Pinia → dùng 1 module-level `ref` singleton làm state dùng chung giữa 2 component,
  thay vì thêm store. Đây là tiền lệ đầu tiên cho kiểu chia sẻ state này giữa AppShell và 1 view —
  các hạng mục sau nếu cần state tương tự (dùng chung giữa khung app và view con) nên theo mẫu
  composable singleton + "nonce" (số tăng dần) để `watch` luôn bắn kể cả khi giá trị lặp lại, thay
  vì theo mẫu Pinia/store riêng.
- Pattern xử lý "điều hướng trước khi mount": gọi chung 1 hàm consume ở cả `onMounted` lẫn
  `watch(nonce)` của component nhận state — tránh bỏ lỡ sự kiện khi component đích chưa tồn tại
  trong cây lúc nonce đổi (ví dụ bấm lịch sử từ màn Cài đặt rồi mới điều hướng sang Hỏi đáp).

Trang wiki nên cập nhật:
- `wiki/pages/kien-truc-ky-thuat.md` — bổ sung mẫu "composable singleton dùng chung giữa AppShell
  và view con" (khi chưa cần Pinia).
- `wiki/pages/nghiep-vu-cot-loi.md` / phần Hỏi đáp — cập nhật vị trí UI "Lịch sử hội thoại" nay
  thuộc khung app, không riêng view Hỏi đáp.
