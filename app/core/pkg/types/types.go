// Package types định nghĩa các type/const/enum dùng chung giữa core (Go) và ui (Vue)
// qua IPC. Mỗi type ở đây PHẢI có bản sao tương ứng trong app/ui/src/shared/types.ts.
//
// Quy ước thêm type mới:
//  1. Định nghĩa struct/const ở đây trước, dùng tag `json:"..."` camelCase để khớp
//     dữ liệu JSON gửi qua IPC.
//  2. Thêm interface/type tương ứng trong app/ui/src/shared/types.ts, cùng tên field.
//  3. Không định nghĩa lặp type dùng chung ở nơi khác trong app/core hay app/ui.
package types

// ExampleContract là struct ví dụ minh hoạ quy ước — xoá khi có type thật đầu tiên.
type ExampleContract struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
