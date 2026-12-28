# Kế hoạch triển khai: S-05 — Tải danh sách model

- `app/core/pkg/types/types.go`: thêm `RemoteModel {ID, DisplayName string}`.
- `app/ui/src/shared/types.ts`: thêm `RemoteModel` tương ứng (camelCase).
- `app/core/internal/connections/connections.go`: thêm `ListRemoteModels(conn types.ModelConnection) ([]types.RemoteModel, error)`
  — tái dùng cách dựng request/auth header như `TestConnection`, gọi `GET {base_url}/models`,
  decode JSON vào struct nội bộ có cả 2 dạng field (`data[].id` kiểu OpenAI, `models[].name` kiểu Ollama),
  ưu tiên `data`, fallback `models`; trả lỗi rõ ràng nếu cả 2 đều rỗng và HTTP status không lỗi (JSON lạ).
- `app/core/app.go`: thêm binding `ListRemoteModels`.
- `app/ui/src/composables/useConnections.ts`: thêm hàm `listRemoteModels(conn)` gọi IPC, không đổi state chung (trả kết quả cho view tự quản lý bảng editable).
- `app/ui/src/views/CaiDatView.vue`: thêm nút "Tải danh sách model" cạnh "Kiểm tra kết nối"; khi bấm, gọi `listRemoteModels` với form hiện tại, đổ vào bảng editable (mã model + tên hiển thị, mặc định = mã model, input sửa được), nút "Chọn" trên mỗi dòng set `newConnDefaultModelId` + tên hiển thị tương ứng để lưu cùng `handleSaveNewConnection`.

## Quyết định kỹ thuật chính

- Không thêm bảng DB mới: tên hiển thị người dùng sửa chỉ áp dụng cho model được chọn làm `defaultModelId` của kết nối (đúng field đã có), không lưu danh sách model riêng (ngoài phạm vi spec).
- Parse JSON generic bằng struct Go có 2 field optional, tránh phụ thuộc thư viện ngoài.

## Rủi ro / BR liên quan

- API key/test connection (S-04) phải dùng chung logic set header — tránh lặp code bằng việc tách hàm `buildAuthenticatedRequest` dùng chung giữa `TestConnection` và `ListRemoteModels`.
