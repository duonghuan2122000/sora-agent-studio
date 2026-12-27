# Đặc tả tính năng: Hợp đồng event khung

**Mã PBI**: N-03
**Hạng mục lộ trình**: N-03
**Ngày tạo**: 2026-12-27
**Trạng thái**: Nháp

## Mô tả tổng quan

Tạo file hợp đồng event khung dùng chung giữa Core (Go) và UI (Vue): `app/core/pkg/events/events.go` và `app/ui/src/shared/events.ts`. Hai file hiện chỉ cần rỗng về nội dung nghiệp vụ — chỉ có một hằng số ví dụ và một đoạn comment quy ước — để các hạng mục sau (N-04, M-07, S-02, S-06...) có chỗ thêm hằng số event thật mà không phải tự bịa quy ước mới.

## Kịch bản & luồng người dùng

### Luồng chính
Một lập trình viên (BE hoặc FE) khi cần thêm một event IPC mới, mở đúng một trong hai file này, đọc comment quy ước, và thêm hằng số theo đúng mẫu — tên hằng số và giá trị chuỗi khớp nhau giữa Go và TS.

### Kịch bản chấp nhận
1. Dev đọc `events.go`, thấy comment giải thích quy ước đặt tên + ví dụ, copy mẫu để thêm hằng số mới.
2. Dev đọc `events.ts`, thấy cấu trúc tương ứng bằng TypeScript, thêm hằng số mới khớp phía Go.
3. `go build ./...` và `vue-tsc --noEmit` đều pass sau khi hai file tồn tại.

### Trường hợp biên
- Không có logic runtime nào khác ngoài khai báo hằng số — không kéo theo import/dependency ngoài.

## Yêu cầu chức năng

- **FR-001**: Tồn tại file `app/core/pkg/events/events.go` khai báo package `events`, có đúng 1 hằng số ví dụ kiểu string và comment nêu quy ước đặt tên/thêm hằng số mới.
- **FR-002**: Tồn tại file `app/ui/src/shared/events.ts` khai báo đúng 1 hằng số ví dụ (giá trị chuỗi khớp với hằng số ví dụ phía Go) và comment nêu cùng quy ước.
- **FR-003**: Comment trong mỗi file phải đóng vai trò README ngắn tại chỗ: giải thích vì sao event cần hằng số tập trung (tránh hard-code chuỗi), cách đặt tên, và yêu cầu đồng bộ hai phía khi thêm mới.

## Tiêu chí thành công

- **SC-001**: Hai file tồn tại đúng đường dẫn.
- **SC-002**: `go build ./...` (trong `app/core`) chạy không lỗi.
- **SC-003**: `vue-tsc --noEmit` (trong `app/ui`) chạy không lỗi.
- **SC-004**: Một dev mới đọc comment trong file có thể biết cách thêm hằng số event mới mà không cần hỏi thêm.

## Giả định

- Hằng số ví dụ dùng tên `ExampleEvent` (Go) / `EXAMPLE_EVENT` (TS, theo quy ước UPPER_SNAKE_CASE cho const event ở TS) với cùng giá trị chuỗi `"example:event"` — namespacing dạng `domain:action` để tránh đụng tên khi số lượng event tăng.
- Không tạo logic emit/listen thật ở hạng mục này — N-03 chỉ là khung hợp đồng, việc dùng event thật thuộc các hạng mục sau.

## Ngoài phạm vi

- Không implement cơ chế phát/nhận event thật (wails events EventsEmit/EventsOn) — chỉ khai báo hằng số tên event.
- Không đụng tới `types.go`/`types.ts` (thuộc N-04).
