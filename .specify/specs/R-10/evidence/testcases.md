# Bằng chứng test — R-10

## T003: `app/ui/src/views/HoiDapView.layout.spec.ts`

| Test case | Input | Expected | Actual | Kết quả |
|---|---|---|---|---|
| Render 12 hội thoại | `AppShell` + `HoiDapView` với 12 mục lịch sử giả lập | Nav AppShell (2 mục) và 12 mục lịch sử cùng render không lỗi | Đúng như kỳ vọng | PASS |
| AppShell khoá chiều cao | Đọc source `AppShell.vue` | `.sora-app-shell` có `height: 100vh` + `overflow: hidden`, không còn `min-height: 100vh` | Đúng như kỳ vọng | PASS |
| HoiDapView khoá chiều cao + cuộn riêng | Đọc source `HoiDapView.vue` | `.sora-view--hoi-dap` có `height: 100%` + `overflow: hidden`; `__sidebar`/`__main` có `min-height: 0`; `__history`/`__chat` vẫn giữ `overflow: auto` | Đúng như kỳ vọng | PASS |

Giới hạn: môi trường cloud không có GUI thật (xem `wiki/pages/moi-truong-thi-cong.md`), jsdom không tính layout/scrollHeight thật nên không đo trực tiếp được SC-001 (`scrollHeight` toàn trang) bằng vitest. Thay vào đó xác nhận qua đọc CSS nguồn đúng selector/thuộc tính — đủ cho thay đổi thuần CSS, không đổi DOM.

## Kết quả chạy toàn bộ kiểm tra

```
$ npx vitest run
 Test Files  1 failed | 25 passed (26)
      Tests  1 failed | 115 passed (116)
```

1 test thất bại (`HoiDapView.spec.ts > hiện panel "Chỉ số nổi bật" khi bấm link trong câu trả lời`) là **lỗi có sẵn từ trước**, không liên quan tới R-10 — đã xác minh bằng cách stash thay đổi R-10 và chạy lại, lỗi vẫn xuất hiện y hệt trên code gốc.

```
$ npx eslint .
✖ 1 problem (0 errors, 1 warning)   # cảnh báo v-html có sẵn từ trước (R-08), không liên quan R-10

$ npx vue-tsc --noEmit
(không có lỗi)
```
