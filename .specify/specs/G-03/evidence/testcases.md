# Test case: G-03 — Soát lại layout CaiDatView khớp Settings.dc.html

## T001 — Khoá `min-height:0` + `overflow-y:auto` cho vùng cuộn

- **Input**: mở `/#/cai-dat` ở viewport 1280×577 (thấp hơn chiều cao nội dung ~647px).
- **Expected**: `.sora-view--cai-dat` có `overflow-y: auto`, `scrollHeight` (647) > `clientHeight` (577) → cuộn được; `.sora-app-shell__content` (AppShell, cha) vẫn `overflow: hidden` không đổi.
- **Actual**: xác nhận bằng `agent-browser eval` đọc `getComputedStyle` — đúng như expected. Trước khi sửa (ảnh `before.png`), nội dung bị cắt mất phần dưới (nút "Lưu kết nối" không thấy được, không có thanh cuộn).
- **Pass/Fail**: PASS

## T002 — Test CSS xác nhận quy ước cuộn riêng

- **Input**: đọc source CSS của `CaiDatView.vue` (`CaiDatView.layout.spec.ts`).
- **Expected**: `.sora-view--cai-dat` khớp regex có `min-height: 0` và `overflow-y: auto`.
- **Actual**: đúng như expected.
- **Pass/Fail**: PASS

## T003 — Toàn bộ bộ test tự động

```
 Test Files  30 passed (30)
      Tests  159 passed (159)
```

- `vue-tsc --noEmit`: không lỗi.
- `eslint .`: 0 lỗi, 3 cảnh báo `vue/no-v-html` có từ trước (không liên quan G-03).
- **Pass/Fail**: PASS

## Xác nhận trực quan (So khớp bằng mắt — tiêu chí xong)

- `evidence/before.png`: màn Cài đặt ở viewport thấp trước khi sửa — bố cục 1 cột, `max-width`, khối "Kết nối đã lưu" dạng card đã đúng prototype từ trước, nhưng không cuộn được để xem hết form.
- `evidence/result.png`: sau khi cuộn (viewport thấp, đã sửa) — xem được đến cuối form, nút "Lưu kết nối" hiện đầy đủ, sidebar chung không cuộn theo.
- **Pass/Fail**: PASS
