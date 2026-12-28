# Wiki note — R-06: Lưu & hiển thị lại danh sách model đã tải trong Cài đặt

- Đã làm: `model_connections` giờ lưu thêm cột `available_models` (JSON TEXT, mặc định `[]`)
  bên cạnh `default_model_id`. `connections.Repository.List()`/`Save()` đọc/ghi cột này qua
  `encoding/json`. FE (`CaiDatView.vue`) nạp lại `conn.availableModels` vào bảng model khi bấm
  "Sửa" một kết nối đã lưu (không còn reset về rỗng), và giữ nguyên danh sách cũ khi lưu lại
  kết nối nếu người dùng không bấm "Tải danh sách model" lần nữa.
- File code chính:
  - `app/core/database/migrations/0008_model_connections_available_models.sql` — migration mới.
  - `app/core/pkg/types/types.go` ↔ `app/ui/src/shared/types.ts` — `ModelConnection.availableModels`.
  - `app/core/internal/connections/connections.go` — `List()`/`Save()`.
  - `app/ui/src/views/CaiDatView.vue` — `handleEditConnection`, `handleSaveNewConnection`.
  - `app/ui/src/views/CaiDatView.spec.ts` — fixture + test case mới.
- Quyết định tự chọn (không có người dùng tương tác trực tiếp): chọn phương án **thêm 1 cột
  JSON** trong `model_connections` thay vì bảng con riêng — đơn giản nhất, dữ liệu là danh sách
  phẳng 1-1 với kết nối, không cần join/truy vấn riêng.
- Trang wiki nên cập nhật: `wiki/pages/kien-truc-ky-thuat.md` (ví dụ migration JSON column mới,
  không đổi kiến trúc IPC/type); `wiki/pages/lo-trinh-va-lan.md` (đánh dấu R-06 xong khi
  `/sora-new-features` gộp kết quả).
- Không đụng tới: `app/core/app.go`, `useConnections.ts` (chữ ký IPC không đổi, chỉ mở rộng
  field của type có sẵn).
