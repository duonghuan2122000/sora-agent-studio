# M-02 — ghi chú để gắn vào wiki sau

- Đã làm: Context-usage indicator trong header view Hỏi đáp (chưa nối BE, props tĩnh từ ngoài).
- File chính: `app/ui/src/components/ContextUsageBadge.vue` (mới) + test `ContextUsageBadge.spec.ts`; sửa `app/ui/src/views/HoiDapView.vue` (thêm badge vào `__header`, mock `contextUsage = { used, total }`).
- Quyết định: badge **không** prefix `sora-*` (không phải UI control dùng chung, mang tính nghiệp vụ của view Hỏi đáp) — đặt thẳng ở `app/ui/src/components/`, compose lại `sora-progress` sẵn có (làn C-07) thay vì tự vẽ progress bar mới.
- Quy tắc tính %: `Math.min(100, Math.round((used/total)*100))`; `total <= 0` → 0% (tránh NaN/chia 0) — cần giữ quy tắc này khi X-01 nối BE thật.
- Trang wiki nên cập nhật: `wiki/pages/prototype-ui.md` (artboard Hỏi đáp có thêm context-usage badge) và `wiki/pages/kien-truc-ky-thuat.md` nếu liệt kê danh sách component theo làn M.
- Đã chạy: `eslint .` (pass), `vue-tsc --noEmit` (pass), `vitest run` (18 file / 51 test, pass) — log: `.specify/specs/M-02/evidence/test-output.txt`.
