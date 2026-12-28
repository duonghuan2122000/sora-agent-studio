# Đặc tả tính năng: Tải danh sách model

**Mã PBI**: S-05
**Hạng mục lộ trình**: S-05
**Ngày tạo**: 2026-12-28
**Trạng thái**: Nháp

## Mô tả tổng quan

Người dùng đang thêm/sửa một kết nối model ở tab "Model & Provider" (Cài đặt) có thể bấm nút
"Tải danh sách model" để lấy danh sách model mà provider đó hỗ trợ (dựa trên base URL đã nhập),
hiển thị vào một bảng có thể sửa tên hiển thị trước khi lưu làm model mặc định của kết nối.

## Kịch bản & luồng người dùng

### Luồng chính

1. Người dùng nhập/sửa Base URL (và API key nếu cần) của một kết nối.
2. Bấm "Tải danh sách model" → hệ thống gọi `GET {base_url}/models` của provider đó.
3. Danh sách model trả về hiển thị thành bảng editable: mã model + tên hiển thị (mặc định = mã model, cho sửa).
4. Người dùng chọn 1 model trong bảng để đặt làm model mặc định của kết nối, rồi bấm "Lưu kết nối" như luồng đã có.

### Kịch bản chấp nhận

1. Provider trả response chuẩn OpenAI (`{"data":[{"id":"gpt-4o"},...]}`) → bảng hiển thị đủ các model.
2. Provider trả response tối giản kiểu Ollama (`{"models":[{"name":"llama3"}]}`) → bảng vẫn hiển thị đúng các model.
3. Gọi lỗi (mạng, HTTP lỗi, JSON không đúng định dạng) → hiển thị thông báo lỗi, không làm vỡ bảng kết nối đã lưu.

### Trường hợp biên

- Base URL rỗng → báo lỗi ngay, không gọi request.
- Response rỗng (không có model nào) → bảng hiển thị trạng thái rỗng, không coi là lỗi.
- Response không khớp cả 2 định dạng đã biết → báo lỗi rõ ràng thay vì bảng trống không giải thích.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI gọi `GET {base_url}/models` dùng đúng thông tin xác thực (API key, header) đang nhập trên form, tương tự cách `TestConnection` (S-04) đang dùng.
- **FR-002**: Hệ thống PHẢI parse được cả 2 dạng response: chuẩn OpenAI (`data[].id`) và dạng tối giản kiểu Ollama (`models[].name`).
- **FR-003**: Hệ thống PHẢI hiển thị kết quả thành bảng model, mỗi dòng gồm mã model và tên hiển thị có thể sửa trước khi lưu.
- **FR-004**: Khi gọi lỗi, hệ thống PHẢI hiển thị thông điệp lỗi cho người dùng, không thay đổi dữ liệu kết nối đã lưu.

## Tiêu chí thành công

- **SC-001**: Với provider trả response OpenAI hợp lệ, 100% model trong response xuất hiện đúng trong bảng.
- **SC-002**: Với provider trả response tối giản kiểu Ollama, danh sách model vẫn hiển thị đúng (không cần cấu hình thêm).
- **SC-003**: Người dùng sửa tên hiển thị của 1 model và chọn làm mặc định, sau khi lưu kết nối thì model mặc định hiển thị đúng tên đã sửa.

## Giả định

- Tái dùng chính form "Thêm/sửa kết nối" đã có ở S-01/S-03/S-04, không tạo màn hình riêng.
- "Tên hiển thị" của model chỉ lưu trong `defaultModelId`/tên hiển thị tại FE cho bản ghi kết nối hiện có (chưa cần bảng riêng lưu nhiều model/kết nối — ngoài phạm vi hạng mục này).

## Ngoài phạm vi

- Lưu nhiều model khả dụng/kết nối (chỉ lưu đúng 1 model mặc định như field `defaultModelId` đã có).
- Tự động làm mới danh sách model định kỳ.
