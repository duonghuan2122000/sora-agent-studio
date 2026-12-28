# Kế hoạch (chế độ gọn) — R-06

## File thêm/sửa

- `app/core/database/migrations/0008_model_connections_available_models.sql` — thêm cột
  `available_models TEXT NOT NULL DEFAULT '[]'` vào `model_connections`.
- `app/core/pkg/types/types.go` + `app/ui/src/shared/types.ts` — thêm field
  `AvailableModels []RemoteModel` / `availableModels: RemoteModel[]` vào `ModelConnection`.
- `app/core/internal/connections/connections.go` — `List()` đọc cột `available_models` (JSON
  unmarshal), `Save()` marshal `conn.AvailableModels` ghi vào cột đó (INSERT + UPDATE).
- `app/ui/src/views/CaiDatView.vue` — `handleEditConnection` nạp `conn.availableModels` vào
  `availableModels.value` thay vì reset `[]`; `handleSaveNewConnection` đưa
  `availableModels.value` (hoặc giữ nguyên của bản ghi cũ nếu chưa tải lại) vào object gửi
  `SaveConnection`.
- `app/ui/src/views/CaiDatView.spec.ts` — thêm fixture `availableModels` + test case R-06.

## Quyết định kỹ thuật chính

- **Lưu trữ**: thêm 1 cột JSON (`available_models`) trong `model_connections` thay vì bảng
  con riêng — dữ liệu chỉ là danh sách phẳng `{id, displayName}` gắn 1-1 theo kết nối, không
  cần truy vấn/join riêng, đúng pattern migration runner tự viết của dự án (ALTER TABLE, không
  ORM).
- Không đổi IPC method nào (`ListConnections`, `SaveConnection` giữ nguyên chữ ký) — chỉ mở
  rộng field của type `ModelConnection` đã có, nên không cần sửa `app/core/app.go` hay
  `useConnections.ts`.

## Rủi ro / BR liên quan

- Phải giữ `availableModels` cũ khi người dùng sửa kết nối mà không bấm "Tải danh sách model"
  lại (không ghi đè thành rỗng) — xử lý ở FE bằng cách fallback về `existing?.availableModels`.
