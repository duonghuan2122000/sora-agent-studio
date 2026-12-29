# Đặc tả tính năng: Tích hợp updater chính thức (GitHub Releases)

**Mã PBI**: U-04
**Hạng mục lộ trình**: U-04
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

Wails v3 (đã migrate xong ở làn `W`) có sẵn package updater chính thức (`app.Updater`). Cần cấu hình nó trỏ về GitHub Releases của repo dự án (nguồn phát hành đã có từ `U-02`/`U-03`), so sánh version release mới nhất với version đang chạy (`VERSION`, từ `U-01`) để biết có bản cập nhật hay không — chưa cần UI/tải về/cài đặt thật ở hạng mục này.

## Kịch bản & luồng người dùng

### Luồng chính
App khởi động, cấu hình updater trỏ repo GitHub. Khi gọi kiểm tra cập nhật, updater hỏi GitHub Releases: nếu có bản mới hơn version hiện tại → báo có bản cập nhật (kèm thông tin release); nếu không → báo đang ở bản mới nhất; nếu không hỏi được (lỗi mạng) → báo lỗi, không làm app crash.

### Kịch bản chấp nhận
1. Mock nguồn release trả về version **mới hơn** version hiện tại → kiểm tra cập nhật trả về đúng release đó.
2. Mock nguồn release trả về version **cũ hơn hoặc bằng** version hiện tại → kiểm tra cập nhật báo "đã là bản mới nhất" (không trả về release nào).
3. Mock nguồn release trả về **lỗi mạng** → kiểm tra cập nhật trả về lỗi, không panic/crash app, không có goroutine treo.

### Trường hợp biên
- Chưa cần UI hiển thị (cửa sổ thông báo cập nhật) ở hạng mục này — dùng chế độ headless (`updater.WindowNone`), chỉ kiểm tra logic Check(), không tải/cài đặt.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI cấu hình `app.Updater` với provider trỏ đúng repo GitHub của dự án và `CurrentVersion` lấy từ biến version hiện có (`U-01`), không hard-code lặp lại version ở nơi khác.
- **FR-002**: Khi nguồn release có bản mới hơn version hiện tại, kiểm tra cập nhật PHẢI trả về đúng thông tin release đó.
- **FR-003**: Khi nguồn release không có bản mới hơn (cũ hơn hoặc bằng), kiểm tra cập nhật PHẢI báo "đã là bản mới nhất" (không trả về release, không lỗi).
- **FR-004**: Khi nguồn release không truy cập được (lỗi mạng), kiểm tra cập nhật PHẢI trả về lỗi rõ ràng, không làm app crash hay treo.
- **FR-005**: Cấu hình updater PHẢI đặt ở chế độ không mở cửa sổ (headless) — không yêu cầu UI cập nhật ở hạng mục này.

## Tiêu chí thành công

- **SC-001**: Unit test với mock nguồn release trả về 3 trường hợp (mới hơn/cũ hơn/bằng) → đúng 3 kết quả như FR-002/FR-003.
- **SC-002**: Unit test mô phỏng lỗi mạng → trả lỗi, test không timeout/panic, xác nhận không crash.
- **SC-003**: `go build ./...` + `go test -tags gtk3 ./...` (trong `app/core`) qua, không lỗi.

## Giả định

- Repo GitHub của dự án là `duonghuan2122000/sora-agent-studio` (khớp cấu hình `gh`/remote hiện tại).
- Chưa cần ký số (`PublicKey`/Ed25519) ở hạng mục này — đó là `U-05` (phụ thuộc `U-04`).
- Chưa expose qua IPC cho UI gọi (không có hạng mục nào trong hai bảng U-04/U-05 yêu cầu — việc đó thuộc nhóm UI/tray khác nếu có, không phải U-04).

## Ngoài phạm vi

- Không xây UI thông báo/tải cập nhật.
- Không ký số release (`U-05`).
- Không tự động poll định kỳ (`Config.CheckInterval`) — chỉ cấu hình kiểm tra theo yêu cầu (gọi `Check()` khi cần).
