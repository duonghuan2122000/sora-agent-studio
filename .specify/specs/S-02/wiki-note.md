# S-02 — BE: migration model_connections + IPC CRUD

Chạy bằng `/sora-new-feature S-02 --batch`: không sửa `docs/lo-trinh.md`/`wiki/`, chỉ ghi note này.

## Đã làm

- Migration `app/core/database/migrations/0002_model_connections.sql`: bảng
  `model_connections` (name, base_url, api_key, default_model_id, auth_header,
  is_default) + unique partial index `idx_model_connections_single_default`
  (`WHERE is_default = 1`) đảm bảo chỉ 1 kết nối mặc định tại một thời điểm ở
  tầng DB, bên cạnh logic transaction ở tầng repository.
- `app/core/internal/connections/connections.go`: `Repository` CRUD
  (`List`, `Save` — tạo mới khi `ID == 0`, cập nhật khi khác 0, `Delete`,
  `SetDefault`), mỗi lần đặt `is_default` đều bỏ cờ mặc định của bản ghi khác
  trong cùng transaction.
- IPC bind trên `App` (`app/core/app.go`, theo đúng pattern Wails hiện có —
  bind trực tiếp method của `App`, chưa có lớp service riêng trong `pkg/` để
  theo): `ListConnections`, `SaveConnection`, `DeleteConnection`,
  `SetDefaultConnection`.
- Type dùng chung `ModelConnection` thêm vào cuối
  `app/core/pkg/types/types.go` và `app/ui/src/shared/types.ts` (không event
  mới nên không sửa `events.go`/`events.ts`).
- Unit test `app/core/internal/connections/connections_test.go`: CRUD cơ bản
  + test "chỉ 1 kết nối là mặc định tại một thời điểm" (`TestOnlyOneDefaultAtATime`).

## Quyết định tự chọn

- **api_key**: lưu **plaintext** trong SQLite local, có comment TODO ngay tại
  migration và tại struct `ModelConnection` ghi rõ cần mã hoá tại rest ở hạng
  mục sau (vd AES-GCM + key lưu OS keychain). Lý do: DB hoàn toàn local, chưa
  có cơ chế đồng bộ/export, đây mới là khung CRUD — mã hoá sớm tăng rủi ro
  thiết kế sai mà chưa có yêu cầu bảo mật cụ thể.
- Không tạo lớp "service" riêng trong `app/core/pkg/` vì pattern hiện tại của
  dự án là bind thẳng method trên `App` (xem `Greet` trong `app.go`); logic
  thật nằm ở `internal/connections` theo đúng nguyên tắc "internal không export
  qua IPC trực tiếp".

## Kiểm tra

```
go build ./internal/... ./pkg/...
go vet ./internal/... ./pkg/...
go test ./internal/... ./pkg/...
golangci-lint run ./internal/... ./pkg/...
```

Tất cả pass. `go build ./...` (bao gồm `main.go`) lỗi `pattern all:frontend/dist:
no matching files found` — lỗi này **đã tồn tại trước khi có thay đổi này**
(xác nhận bằng `git stash` rồi build lại), do chưa build frontend Vue, không
liên quan tới S-02.
