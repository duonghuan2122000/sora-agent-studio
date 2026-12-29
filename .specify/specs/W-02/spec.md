# Đặc tả tính năng: Migrate khung app sang Wails v3

**Mã PBI**: W-02
**Hạng mục lộ trình**: W-02
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

Chuyển entrypoint và `App` ở `app/core` từ Wails v2 (`wails.Run`, `runtime.*` theo context) sang Wails v3 (`application.New`, service, `app.Event`/`app.Dialog`/`app.Window`), giữ nguyên toàn bộ method bind và tên event để phía UI không đổi hợp đồng.

## Kịch bản & luồng người dùng

### Luồng chính
Người dùng mở app → cửa sổ hiện đúng kích thước/màu nền cũ → gửi câu hỏi, nhận stream, đính kèm file, xuất Markdown như trước.

### Kịch bản chấp nhận
1. `go build ./...` và `go test ./...` trong `app/core` pass, không sửa test hiện có.
2. Các method bind (18 method) giữ nguyên tên và chữ ký.
3. Các sự kiện `ChatStreamChunk`, `ChatStreamDone`, `ChatProcessingStep`, `FileParsingStarted`, `FileParsingDone` vẫn phát đúng tên và payload.
4. Hộp thoại chọn file (nhiều file) và lưu file Markdown hoạt động.

### Trường hợp biên
- Test dựng `App` không qua khởi động (không có app Wails) phải vẫn chạy: mọi chỗ phát event/dialog phải kiểm tra nil như hiện tại.

## Yêu cầu chức năng

- **FR-001**: `main.go` PHẢI dùng `application.New` + cửa sổ qua `app.Window.NewWithOptions` + `app.Run()`, giữ Title/kích thước 1024×768 và màu nền.
- **FR-002**: `App` PHẢI đăng ký như service (`application.NewService`) và nhận `*application.App` qua constructor.
- **FR-003**: Khởi động DB phải chạy trong `ServiceStartup` (thay `startup`).
- **FR-004**: Mọi `runtime.EventsEmit` PHẢI chuyển sang `app.Event.Emit` với cùng tên hằng số.
- **FR-005**: `SelectFiles` PHẢI dùng `app.Dialog.OpenFileWithOptions(...).PromptForMultipleSelection()`; `ExportMarkdownFile` PHẢI dùng `SaveFileWithOptions(...).PromptForSingleSelection()`.
- **FR-006**: Mọi chỗ kiểm `a.ctx == nil` PHẢI đổi thành kiểm `a.app == nil`, giữ hành vi test.

## Tiêu chí thành công

- **SC-001**: Toàn bộ test Go hiện có pass không sửa file test.
- **SC-002**: Không còn import `github.com/wailsapp/wails/v2` trong `app/core`.

## Giả định

- Việc sinh lại binding FE và nối `@wailsio/runtime` thuộc `W-03`; W-02 chỉ đảm bảo phần Go.
- Tên method bind và tên event không đổi nên FE chưa cần sửa trong W-02.

## Ngoài phạm vi

- Sinh binding và sửa import FE (`W-03`).
- Cập nhật tài liệu/`wails.json` sang schema v3 (`W-04`).
