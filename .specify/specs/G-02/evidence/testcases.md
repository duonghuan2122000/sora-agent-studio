# Test case: G-02 — Ẩn "Lịch sử hội thoại" ở các màn khác Hỏi đáp

## T001/T002 — Ẩn khối ở Cài đặt, hiện lại khi quay về Hỏi đáp

- **Input**: mount `AppShell` ở route `/cai-dat`, có 2 hội thoại mock.
- **Expected**: `.sora-app-shell__history` không tồn tại, `.sora-app-shell__history-item` = 0 phần tử, nhưng `ListConversations` vẫn được gọi (dữ liệu vẫn tải, chỉ ẩn render). Điều hướng sang `/hoi-dap` → `.sora-app-shell__history` tồn tại lại, đủ 2 mục.
- **Actual**: đúng như expected (test `AppShell.spec.ts`: "G-02: ẩn khối 'Lịch sử hội thoại'...").
- **Pass/Fail**: PASS

## T001 — Bấm mục lịch sử ở Hỏi đáp vẫn mở đúng hội thoại

- **Input**: mount `AppShell` ở `/hoi-dap`, bấm mục lịch sử thứ 2.
- **Expected**: `GetConversation` được gọi với đúng id (2).
- **Actual**: đúng như expected.
- **Pass/Fail**: PASS

## T003 — Toàn bộ bộ test tự động

```
 Test Files  29 passed (29)
      Tests  158 passed (158)
```

- `vue-tsc --noEmit`: không lỗi.
- `eslint .`: 0 lỗi, 3 cảnh báo `vue/no-v-html` có từ trước (không liên quan G-02).
- **Pass/Fail**: PASS

## Xác nhận trực quan (So khớp bằng mắt — tiêu chí xong)

- Chạy `npm run dev`, mở `agent-browser` headless tại `/#/cai-dat`, chụp `evidence/result.png`.
- Ảnh xác nhận: sidebar chung ở màn Cài đặt chỉ còn brand, nav, "Phiên hỏi đáp mới", user — không còn mục "Lịch sử hội thoại".
- **Pass/Fail**: PASS
