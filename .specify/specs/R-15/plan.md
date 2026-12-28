# Kế hoạch triển khai — R-15 (chế độ gọn)

## File thêm/sửa

- `app/ui/src/composables/useConversationHistory.ts` (mới) — state singleton module-level:
  `historyItems`, `activeConversationId`, `pendingConversationId`, `pendingNonce`,
  `newSessionNonce`; hàm `loadHistory()`, `openFromHistory(id)`, `requestNewSession()`; export
  `resetConversationHistory()` chỉ dùng cho test (tránh rò rỉ state singleton giữa các `it()`).
- `app/ui/src/components/AppShell.vue` — thêm UI "Phiên hỏi đáp mới" + "Lịch sử hội thoại" vào
  sidebar (dùng composable trên), `onMounted` gọi `loadHistory()`; bấm 1 mục → `openFromHistory(id)`
  + điều hướng `/hoi-dap` nếu chưa ở đó; bấm nút mới → `requestNewSession()` + điều hướng tương tự.
  Thêm CSS tương ứng (copy/điều chỉnh từ CSS cũ của `HoiDapView.vue`).
- `app/ui/src/views/HoiDapView.vue` — bỏ UI "Phiên hỏi đáp mới"/"Lịch sử hội thoại"/user info khỏi
  sidebar riêng (chỉ còn "File trong phiên này"); dùng composable để: đồng bộ
  `activeConversationId` từ `conversationId` hiện có; `onMounted` + `watch(pendingNonce)` cùng gọi 1
  hàm `consumePendingConversation()` (xử lý cả 2 trường hợp: nonce tăng trước khi mount — điều
  hướng từ màn khác — và tăng khi đã mount sẵn); `watch(newSessionNonce)` gọi `resetChat()`.
- `app/ui/src/components/AppShell.spec.ts`, `app/ui/src/views/HoiDapView.spec.ts`,
  `app/ui/src/views/HoiDapView.layout.spec.ts` — cập nhật theo cấu trúc DOM mới + thêm test case
  cho 3 tiêu chí xong của R-15.

## Quyết định kỹ thuật chính

- Dùng composable singleton (1 module-level `ref`), không thêm Pinia — đúng quy ước hiện tại của
  dự án (chưa dùng store ngoài).
- Dùng nonce (`pendingNonce`/`newSessionNonce`, số tăng dần) thay vì chỉ 1 `ref<number|null>`/
  boolean, để `watch` vẫn bắn đúng khi bấm lại cùng 1 mục lịch sử hoặc bấm "mới" nhiều lần liên
  tiếp (nếu chỉ đổi giá trị id/boolean, 2 lần bấm giống nhau sẽ không kích hoạt `watch`).
- Xử lý "điều hướng trước khi mount" bằng cách gọi chung 1 hàm consume cả ở `onMounted` lẫn
  `watch(pendingNonce)` — tránh bỏ lỡ pending khi `AppShell` tăng nonce lúc `HoiDapView` chưa tồn
  tại trong cây component (ví dụ đang ở `/cai-dat`).

## Rủi ro / BR liên quan

- Rủi ro: nhiều instance `HoiDapView`/`AppShell` được `mount()` trong test (vitest) không unmount
  giữa các `it()` sẽ giữ watcher cũ sống, cùng phản ứng với 1 lần đổi state singleton ở test sau,
  gây sai lệch khó debug — xử lý bằng cách luôn `unmount()` sau mỗi test (wrapper helper +
  `afterEach`) trong các spec file liên quan.
- BR liên quan: mục 3.1 "Hỏi đáp thông tin cơ bản" (`docs/nghiep-vu.md`) — lưu/xem lại lịch sử hội
  thoại; không đổi nghiệp vụ, chỉ đổi vị trí UI.
