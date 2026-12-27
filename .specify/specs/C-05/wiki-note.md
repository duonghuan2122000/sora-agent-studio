# C-05 — sora-tabs + sora-nav-item

- Component: `app/ui/src/components/sora-tabs/` gồm `sora-tabs.vue` (+ `sora-tabs.scss`)
  và `sora-nav-item.vue` (+ `sora-nav-item.scss`).
- `sora-tabs`: props `items: SoraTabItem[]` (`{ key, label }`), `activeKey: string`;
  emit `update:activeKey` khi click tab — dùng được với `v-model:activeKey`.
- `sora-nav-item`: item điều hướng đứng riêng (sidebar), props `label`, `active?`,
  emit `click`; dùng chung biến màu/spacing từ N-05 (`$color-accent-soft`, `$radius-md`...).
- Style tham khảo `prototype/Components.dc.html` mục "sora-tabs / sora-nav-item".
- Test: `sora-tabs.spec.ts` — click tab thứ 2 emit `update:activeKey` đúng key,
  class `sora-tabs__item--active` khớp `activeKey`.
- Quyết định tự chọn: tách `sora-nav-item` thành component riêng trong cùng thư mục
  `sora-tabs/` (không phải sub-component của sora-tabs) vì dòng lộ trình liệt kê
  hai component độc lập dùng chung ngữ cảnh điều hướng.
