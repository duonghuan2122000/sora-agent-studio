# Wiki note — N-04: Hợp đồng type khung

- Đã tạo `app/core/pkg/types/types.go` (package `types`, struct `ExampleContract` ví dụ, tag json camelCase) và `app/ui/src/shared/types.ts` (interface `ExampleContract` tương ứng).
- Quy ước: mỗi type dùng chung phải có bản sao ở cả hai phía, không định nghĩa lặp nơi khác. Giống quy ước event ở N-03.
- Xoá 2 file `.gitkeep` cũ ở `app/core/pkg/` và `app/ui/src/shared/`.
- Không có quyết định/BR mới, không đổi nghiệp vụ.
- Trang wiki nên cập nhật: `wiki/pages/kien-truc-ky-thuat.md` (mục hợp đồng type/const dùng chung — thêm ghi chú đã có file khung tại 2 đường dẫn trên).
- Test: `go build ./pkg/...` và `npx vue-tsc --noEmit` đều qua (log: `.specify/specs/N-04/evidence/testcases.md`).
