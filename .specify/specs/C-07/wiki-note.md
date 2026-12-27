# C-07 — sora-progress + sora-spinner + sora-avatar

- Thêm 3 component FE mới tại `app/ui/src/components/`:
  - `sora-progress` (`sora-progress.vue/.scss/.spec.ts`): props `percent: number`, `label?: string`; render thanh progress + nhãn %, khớp `prototype/Components.dc.html` phần "sora-progress / sora-spinner / sora-avatar".
  - `sora-spinner` (`sora-spinner.vue/.scss/.spec.ts`): không props, vòng xoay CSS animation, `role="status"` — dùng được làm khối "đang xử lý" ở làn M (M-07/M-08 có thể import trực tiếp).
  - `sora-avatar` (`sora-avatar.vue/.scss/.spec.ts`): props `initials?: string`, `src?: string`; hiển thị ảnh nếu có `src`, fallback initials.
- Theo đúng pattern component hiện có (`sora-tag`, `sora-chat-bubble`): mỗi component 1 thư mục riêng, SCSS `@use '../../styles/variables'`, test Vitest + Vue Test Utils, không dùng UI library ngoài.
- `npm run check` (eslint + vue-tsc + vitest) pass toàn bộ 12 test file / 34 test.
- Không cần sửa `events.ts`/`types.ts` (3 component này không qua IPC).
