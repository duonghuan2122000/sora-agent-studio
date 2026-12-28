# Bằng chứng test — R-15

## T004: `app/ui/src/components/AppShell.spec.ts` (thêm 3 test case mới)

| Test case | Input | Expected | Actual | Kết quả |
|---|---|---|---|---|
| SC-001: hiện lịch sử ở màn Cài đặt | Mount `AppShell` với route `/cai-dat`, 2 hội thoại giả lập | `ListConversations` được gọi, `AppShell` render đủ 2 `.sora-app-shell__history-item` dù không ở `/hoi-dap` | Đúng như kỳ vọng | PASS |
| SC-002: bấm 1 mục lịch sử từ Cài đặt | Bấm mục lịch sử thứ 2 khi đang ở `/cai-dat` | Route chuyển `/hoi-dap`; `GetConversation(2)` được gọi | Đúng như kỳ vọng | PASS |
| SC-003: bấm "Phiên hỏi đáp mới" từ Cài đặt | Bấm nút `.sora-app-shell__new-session` khi đang ở `/cai-dat` | Route chuyển `/hoi-dap` | Đúng như kỳ vọng | PASS |

## T005: `app/ui/src/views/HoiDapView.spec.ts` (cập nhật)

| Test case | Input | Expected | Actual | Kết quả |
|---|---|---|---|---|
| FR-004: không còn sidebar cũ | Mount `HoiDapView` riêng | `.sora-hoi-dap__new-session` và `.sora-hoi-dap__history` không tồn tại, `.sora-hoi-dap__files` vẫn còn | Đúng như kỳ vọng | PASS |
| SC-004a: mở hội thoại qua state dùng chung (R-01 giữ nguyên) | Gọi `useConversationHistory().openFromHistory(2)` | `GetConversation(2)` được gọi, tin nhắn hiển thị đúng, `activeConversationId` = 2 | Đúng như kỳ vọng | PASS |
| SC-004b: "Phiên hỏi đáp mới" qua state dùng chung (R-01 giữ nguyên) | Gửi 1 câu hỏi rồi gọi `useConversationHistory().requestNewSession()` | Khung chat về trống, không xoá hội thoại cũ, `ListConversations` chỉ gọi thêm đúng 1 lần (lúc có conversationId thật, reset không gọi lại) | Đúng như kỳ vọng | PASS |

## T006: `app/ui/src/views/HoiDapView.layout.spec.ts` (R-10 — vẫn phải đúng sau khi di chuyển)

| Test case | Input | Expected | Actual | Kết quả |
|---|---|---|---|---|
| 12 hội thoại render ở AppShell | Mount `AppShell` + `HoiDapView`, 12 hội thoại giả lập | Nav (2 mục) + 12 `.sora-app-shell__history-item` cùng render không lỗi | Đúng như kỳ vọng | PASS |
| AppShell khoá chiều cao + cuộn riêng sidebar lịch sử | Đọc source `AppShell.vue` | `.sora-app-shell` có `height: 100vh`+`overflow: hidden`; `&__sidebar` có `min-height: 0`; `&__history` có `overflow: auto` | Đúng như kỳ vọng | PASS |
| HoiDapView vẫn khoá chiều cao + cuộn riêng khung chat | Đọc source `HoiDapView.vue` | `.sora-view--hoi-dap` có `height: 100%`+`overflow: hidden`; `__sidebar`/`__main` có `min-height: 0`; `__chat` có `overflow: auto` | Đúng như kỳ vọng | PASS |

Giới hạn: môi trường cloud không có GUI thật (xem `wiki/pages/moi-truong-thi-cong.md`), chỉ kiểm
được qua vitest/jsdom (gọi đúng IPC mock + đổi route), không chụp ảnh app chạy thật bằng
`xvfb-run wails dev`.

## Kết quả chạy toàn bộ kiểm tra

```
$ npx vitest run
 Test Files  1 failed | 25 passed (26)
      Tests  1 failed | 123 passed (124)
```

1 test thất bại (`HoiDapView.spec.ts > hiện panel "Chỉ số nổi bật" khi bấm link trong câu trả lời`)
là **lỗi có sẵn từ trước**, không liên quan tới R-15 — đã xác minh bằng cách `git stash` toàn bộ
thay đổi R-15 và chạy lại trên code gốc, lỗi vẫn xuất hiện y hệt (mock `sendMessageMock` trả về
sai shape so với API thật, không phải do thay đổi của R-15).

```
$ npx eslint .
✖ 1 problem (0 errors, 1 warning)   # cảnh báo v-html có sẵn từ trước (R-08), không liên quan R-15

$ npx vue-tsc --noEmit
(không có lỗi)
```
