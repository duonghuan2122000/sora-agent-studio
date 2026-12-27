---
title: Component Library (sora-*)
date: 2026-12-27
tags: [component, ui, lan-c]
sources: [lo-trinh.md, prototype/Components.dc.html]
---

# Component Library (`sora-*`)

Toàn bộ UI control dùng chung của làn `C`, dựng theo đúng `prototype/Components.dc.html`, không dùng UI library ngoài — xem nguyên tắc ở [[kien-truc-ky-thuat]]. Mỗi component một thư mục riêng trong `app/ui/src/components/`, file `.vue` + `.scss` theo BEM (`sora-*`), dùng biến/spacing từ [[kien-truc-ky-thuat]] (N-05), không định nghĩa lại màu/spacing.

## Đã hoàn thành

- **`sora-button`** (C-01, `app/ui/src/components/sora-button/`): props `variant` (`primary|secondary|ghost|danger`, mặc định `primary`), `disabled`, `iconOnly`. Slot mặc định cho label, slot `icon` cho icon. Quyết định: `iconOnly` là flag độc lập kết hợp được với mọi variant, không phải một variant riêng.
- **`sora-tabs` + `sora-nav-item`** (C-05, `app/ui/src/components/sora-tabs/`): `sora-tabs` nhận `items: {key,label}[]` + `activeKey`, emit `update:activeKey` (dùng được `v-model:activeKey`). `sora-nav-item` là component điều hướng đứng riêng (dùng cho sidebar), props `label`/`active?`, emit `click`. Quyết định: đặt 2 component độc lập trong cùng thư mục `sora-tabs/` vì lộ trình liệt kê chung một dòng.
- **`sora-input` + `sora-textarea` + `sora-select`** (C-02, mỗi loại một thư mục riêng trong `app/ui/src/components/`): props `label`, `error`, `modelValue` (v-model qua `update:modelValue`); `sora-select` thêm `options: {value,label}[]`. Trạng thái lỗi dùng class `sora-field--error`. Quyết định: không bọc chung một component `sora-field.vue` trừu tượng (control HTML gốc khác nhau khó gộp gọn) — mỗi component tự quản DOM gốc, chỉ dùng chung style `sora-field` (copy riêng từng thư mục, không import chéo).
- **`sora-tag`** (C-03, `app/ui/src/components/sora-tag/`): prop `tone` (`default|success|warning|danger|neutral`, mặc định `default`), class `sora-tag--<tone>` dùng màu từ `_variables.scss`.
- **`sora-chat-bubble`** (C-06, `app/ui/src/components/sora-chat-bubble/`): prop `role: 'user'|'assistant'` (bắt buộc), slot mặc định cho nội dung. Class `sora-chat-bubble--user` (căn phải, nền accent) / `--assistant` (căn trái, nền surface + border).

## Còn lại (chưa bắt đầu)

C-04 (`sora-file-chip`/`sora-dropzone`), C-07 (`sora-progress`/`spinner`/`avatar`), C-08 (`sora-modal`) — chi tiết props/tiêu chí xong tra `docs/lo-trinh.md` mục 4.
