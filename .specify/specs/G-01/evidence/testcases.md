# Test case: G-01 — Gộp cột "File trong phiên này" vào sidebar chung

## T001/T002 — Bố cục màn Hỏi đáp còn 2 cột, file hiển thị trong sidebar chung

- **Input**: mount `AppShell` ở route `/hoi-dap`, chưa có file → chưa có session file nào.
- **Expected**: `.sora-app-shell__files` không tồn tại khi chưa có file; `HoiDapView` không còn `<aside class="sora-hoi-dap__sidebar">`.
- **Actual**: `AppShell.spec.ts` ("G-01: ...hiện trong sidebar chung khi ở Hỏi đáp, ẩn ở Cài đặt") và `HoiDapView.spec.ts` ("renders file panel, header and chat...") xác nhận đúng như trên.
- **Pass/Fail**: PASS

## T001 — Hiện file trong sidebar chung khi có event `file:parsing-started`

- **Input**: emit `FILE_PARSING_STARTED` với file `a.pdf` khi `AppShell` đang mount ở `/hoi-dap`.
- **Expected**: `.sora-app-shell__files` xuất hiện, chứa tên file `a.pdf`.
- **Actual**: đúng như expected (test `AppShell.spec.ts`).
- **Pass/Fail**: PASS

## T001 — Ẩn khối file khi chuyển sang màn Cài đặt

- **Input**: sau khi có file hiển thị ở `/hoi-dap`, điều hướng router sang `/cai-dat`.
- **Expected**: `.sora-app-shell__files` không còn tồn tại.
- **Actual**: đúng như expected.
- **Pass/Fail**: PASS

## T002 — Kéo-thả file vào khung chat vẫn hoạt động, không còn hiện ở cột cũ

- **Input**: kéo-thả file `a.pdf` vào `.sora-hoi-dap__body`, emit `FILE_PARSING_STARTED`.
- **Expected**: `UploadFile` vẫn được gọi đúng; `.sora-hoi-dap__files` (cột cũ trong `HoiDapView`) không còn tồn tại.
- **Actual**: đúng như expected (test `HoiDapView.spec.ts`: "kéo-thả file thật vào khung chat...").
- **Pass/Fail**: PASS

## T003 — Test layout CSS cập nhật đúng

- **Input**: kiểm tra source CSS của `HoiDapView.vue` không còn selector `.sora-hoi-dap__sidebar`.
- **Expected**: không khớp regex `\.sora-hoi-dap__sidebar\s*\{`.
- **Actual**: đúng như expected (test `HoiDapView.layout.spec.ts`).
- **Pass/Fail**: PASS

## T004 — Toàn bộ bộ test tự động

- Chạy `npx vitest run` trong `app/ui` (sau khi tạo bindings cục bộ bằng `wails3 generate bindings -f "-tags gtk3" -ts` — môi trường mới chưa có `app/ui/bindings/`, thư mục này gitignore nên không commit).
- Kết quả tổng kết:

```
 Test Files  29 passed (29)
      Tests  158 passed (158)
```

- `vue-tsc --noEmit`: không có lỗi.
- `eslint .`: 0 lỗi, 3 cảnh báo `vue/no-v-html` có từ trước (không liên quan G-01).
- **Pass/Fail**: PASS

## Xác nhận trực quan (So khớp bằng mắt — tiêu chí xong)

- Chạy `npm run dev` (FE độc lập, không có BE Go thật trong môi trường cloud này — chỉ xác nhận bố cục/layout, không phải luồng chat thật), mở bằng `agent-browser` headless (Chrome tải qua `agent-browser install`), chụp `evidence/result.png`.
- Ảnh xác nhận: màn Hỏi đáp (mặc định `/hoi-dap`) chỉ còn 2 cột — sidebar chung bên trái (brand, nav Hỏi đáp/Cài đặt, "Phiên hỏi đáp mới", Lịch sử hội thoại, user) và khung chat bên phải — không còn cột "File trong phiên này" riêng, khớp `prototype/Main.dc.html`.
- **Pass/Fail**: PASS
