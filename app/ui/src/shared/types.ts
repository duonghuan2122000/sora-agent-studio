// Type/const/enum dùng chung giữa ui (Vue) và core (Go) qua IPC.
// Mỗi type ở đây PHẢI có bản sao tương ứng trong app/core/pkg/types/types.go.
//
// Quy ước thêm type mới:
//  1. Định nghĩa interface/type ở đây, cùng tên field (camelCase) với struct Go tương ứng.
//  2. Thêm struct tương ứng trong app/core/pkg/types/types.go, dùng tag json camelCase.
//  3. Không định nghĩa lặp type dùng chung ở nơi khác trong app/ui hay app/core.

// ExampleContract là type ví dụ minh hoạ quy ước — xoá khi có type thật đầu tiên.
export interface ExampleContract {
  id: string;
  name: string;
}

/**
 * ModelConnection mô tả một kết nối tới model provider (bảng model_connections).
 * Lưu ý bảo mật: apiKey hiện lưu plaintext trong SQLite local — TODO mã hoá tại rest.
 */
export interface ModelConnection {
  id: number;
  name: string;
  baseUrl: string;
  apiKey: string;
  defaultModelId: string;
  authHeader: string;
  isDefault: boolean;
}
