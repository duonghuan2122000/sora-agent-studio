# Tasks: R-02 — Chọn kết nối thật ở header Hỏi đáp

- [ ] T001 Sửa `app/ui/src/views/HoiDapView.vue`: import `onMounted` từ `vue` và `useConnections` từ `../composables/useConnections`; gọi `useConnections()` lấy `connections`, `setDefault`; gọi `refresh()` trong `onMounted`.
- [ ] T002 Trong `app/ui/src/views/HoiDapView.vue`: xoá mảng `modelOptions` mock; thêm `computed` `modelOptions` map từ `connections.value` sang `{ value: String(c.id), label: c.name }`; thêm `computed` `defaultConnectionId` lấy `id` của connection có `isDefault === true` (rỗng nếu không có).
- [ ] T003 Trong template header của `app/ui/src/views/HoiDapView.vue`: đổi `sora-select` dùng `:model-value="defaultConnectionId"` thay vì hard-code `'claude-sonnet'`, thêm `@update:model-value` gọi hàm `onModelSelect` (gọi `setDefault(Number(id))` khi `id` khác rỗng).
- [ ] T004 [P] Cập nhật mock IPC trong `app/ui/src/views/HoiDapView.spec.ts`: thêm `ListConnections`/`SetDefaultConnection` vào `vi.mock('../../wailsjs/go/main/App', ...)` để không vỡ các test hiện có khi `useConnections` được gọi trong `HoiDapView`.
- [ ] T005 Viết test mới trong `app/ui/src/views/HoiDapView.spec.ts`: given `ListConnections` mock trả về 2 kết nối (1 cái `isDefault: true`) → dropdown header hiển thị đúng 2 option theo tên kết nối (không còn 3 model mock cũ), option mặc định được chọn đúng theo `isDefault`.
- [ ] T006 Viết test trong `app/ui/src/views/HoiDapView.spec.ts`: chọn option khác trong dropdown header → `SetDefaultConnection` được gọi đúng với `id` của kết nối vừa chọn.
- [ ] T007 Chạy `vitest run app/ui/src/views/HoiDapView.spec.ts 2>&1 | tail -40`, sửa lỗi nếu có đến khi pass; sau đó chạy toàn bộ `vitest run`, `eslint .`, `vue-tsc --noEmit` trong `app/ui`, ghi tóm tắt log vào `.specify/specs/R-02/evidence/test-summary.md`.
- [ ] T008 Chụp/ghi bằng chứng: lưu log kết quả test (bước T007) dạng text vào `.specify/specs/R-02/evidence/vitest-output.txt` làm bằng chứng test pass.
