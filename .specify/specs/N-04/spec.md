# Đặc tả tính năng: Hợp đồng type khung

**Mã PBI**: N-04
**Hạng mục lộ trình**: N-04
**Ngày tạo**: 2026-12-27
**Trạng thái**: Hoàn tất

## Mô tả tổng quan

Tạo file hợp đồng type/const/enum dùng chung giữa core (Go) và ui (Vue): `app/core/pkg/types/types.go` và `app/ui/src/shared/types.ts`. Tương tự N-03 (hợp đồng event) nhưng cho type dùng chung — chưa có type nghiệp vụ thật, chỉ 1 struct/interface ví dụ và quy ước thêm type mới.

## Yêu cầu chức năng

- **FR-001**: `app/core/pkg/types/types.go` tồn tại, là package Go hợp lệ, build qua.
- **FR-002**: `app/ui/src/shared/types.ts` tồn tại, export ít nhất 1 type ví dụ, `vue-tsc --noEmit` qua.
- **FR-003**: Mỗi file có comment quy ước: thêm type mới phải có bản sao ở cả hai phía, cùng tên field.

## Tiêu chí thành công

- **SC-001**: `go build ./pkg/...` thành công.
- **SC-002**: `npx vue-tsc --noEmit` không lỗi.
