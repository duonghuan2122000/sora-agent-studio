# S-03 — ghi chú cho wiki (chế độ --batch)

Đã làm: nối tab "Model & Provider" của `CaiDatView.vue` với IPC thật của S-02
(`ListConnections`, `SaveConnection`, `DeleteConnection`, `SetDefaultConnection`), bỏ mock cứng.

File code chính:
- `app/ui/src/composables/useConnections.ts` (mới) — composable CRUD, gọi binding Wails.
- `app/ui/src/views/CaiDatView.vue` — tab model dùng `useConnections`, form "Thêm kết nối mới"
  hỗ trợ cả sửa (nút "Sửa" nạp lại form, lưu dùng cùng id).
- `app/ui/src/views/CaiDatView.spec.ts` (mới) — test IPC qua `vi.mock('../../wailsjs/go/main/App')`.
- `app/ui/wailsjs/go/main/App.d.ts`, `App.js` — bổ sung khai báo 4 hàm còn thiếu (binding chưa
  được `wails generate module` sinh do môi trường cloud không có `wails` CLI).

Quyết định kỹ thuật: không cài `wails` CLI (không có trong môi trường). Thay vì tạo module cầu
nối riêng, bổ sung trực tiếp 4 hàm (`ListConnections`, `SaveConnection`, `DeleteConnection`,
`SetDefaultConnection`) vào `app/ui/wailsjs/go/main/App.d.ts`/`App.js` theo đúng format mà
`wails generate module` tạo ra (gọi `window['go']['main']['App']['<Method>']`) — khi có CLI thật,
chạy lại generate sẽ cho kết quả tương đương, không cần đổi cách gọi ở composable.

Trang wiki nên cập nhật: `wiki/pages/kien-truc-ky-thuat.md` (quy ước thư mục `app/ui/src/composables/`
mới xuất hiện lần đầu — composable gọi IPC cho UI) và `wiki/pages/lo-trinh-va-lan.md` (S-03 xong, làn S).
