# C-02 — sora-input + sora-textarea + sora-select

## Phạm vi
Thêm 3 component form control tự build (không dùng UI library):
- `app/ui/src/components/sora-input/sora-input.vue`
- `app/ui/src/components/sora-textarea/sora-textarea.vue`
- `app/ui/src/components/sora-select/sora-select.vue`

Mỗi component dùng chung style `sora-field` (BEM, tiền tố `sora-*`), nhận props
`label`, `error`, `modelValue` (v-model qua `update:modelValue`); `sora-select`
nhận thêm `options: { value, label }[]`. Trạng thái lỗi thêm class
`sora-field--error`, viền/label đổi màu `$color-danger`, hiển thị dòng
`sora-field__error` dưới control — khớp mô tả trong `prototype/Components.dc.html`
mục "sora-input / sora-textarea / sora-select".

## Test
Mỗi component có `*.spec.ts` kiểm tra render label/modelValue, emit
`update:modelValue` khi nhập/chọn, và hiển thị trạng thái lỗi.

## Evidence
`npm run check` (lint + typecheck + test) trong `app/ui`: pass — 7 test file,
20 test.

## Quyết định tự chọn
- Không dùng component chung `sora-field.vue` bọc 3 loại control (input/textarea/select
  có thuộc tính HTML khác nhau khó trừu tượng gọn) — mỗi component tự quản DOM gốc,
  chỉ dùng chung file SCSS `sora-field.scss` (copy riêng từng thư mục theo nguyên tắc
  mỗi làn sở hữu file riêng, tránh import chéo thư mục).
- Không thêm biến thể `size`/`disabled`/slot icon — ngoài phạm vi dòng lộ trình C-02
  (chỉ yêu cầu `label`, `error`, `modelValue`).
