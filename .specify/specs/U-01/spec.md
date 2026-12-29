# Đặc tả tính năng: Nguồn phiên bản duy nhất (VERSION)

**Mã PBI**: U-01
**Hạng mục lộ trình**: U-01
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

Dự án chưa có nguồn phiên bản (semver) thống nhất — số phiên bản app nằm rải rác/hard-code (`build/config.yml` ghi cố định `0.0.1`). Cần một file `VERSION` ở root làm nguồn sự thật duy nhất, một script đọc file này dùng được cả ở CI lẫn build local, và binary app phải in ra đúng phiên bản đó khi build/chạy — chuẩn bị cho làn `U` (Update App) sau này cần biết phiên bản hiện tại để so sánh với bản mới.

## Kịch bản & luồng người dùng

### Luồng chính
Người thi công (hoặc CI) đổi số phiên bản ở đúng một chỗ (`VERSION`), build lại app, binary phản ánh đúng số đó — không cần sửa nhiều nơi, không bị lệch giữa các nơi hiển thị version.

### Kịch bản chấp nhận
1. File `VERSION` ở root chứa đúng một dòng semver (ví dụ `0.1.0`).
2. `scripts/version.sh` đọc và in ra đúng nội dung `VERSION` (dùng `cat scripts/version.sh` để CI/build local lấy giá trị, ví dụ `VERSION=$(./scripts/version.sh)`).
3. Build binary local, chạy với cờ hiển thị phiên bản → in ra đúng số trong `VERSION` tại thời điểm build.
4. Đổi nội dung `VERSION`, build lại → binary phản ánh số mới, không cần sửa code Go.

### Trường hợp biên
- `VERSION` trống hoặc không đúng định dạng semver: build vẫn chạy được nhưng nên có giá trị fallback hợp lý (ví dụ `dev`) khi không build qua `scripts/version.sh`/ldflags.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI có đúng một file `VERSION` ở root repo, chứa một chuỗi semver duy nhất, là nguồn sự thật cho số phiên bản app.
- **FR-002**: Hệ thống PHẢI có `scripts/version.sh` đọc nội dung `VERSION` và in ra stdout, dùng được trong cả script CI lẫn lệnh build local.
- **FR-003**: Binary app PHẢI có cách hiển thị đúng số phiên bản đã build (qua cờ dòng lệnh hoặc log khởi động), lấy từ `VERSION` tại thời điểm build (qua ldflags), không hard-code số phiên bản khác ở nơi khác trong code Go.
- **FR-004**: Khi build không truyền giá trị version qua ldflags (ví dụ chạy test, chạy `go run` thường), app PHẢI vẫn chạy được với giá trị mặc định hợp lý (không panic, không lỗi).

## Tiêu chí thành công

- **SC-001**: Build binary local bằng lệnh dùng `scripts/version.sh`/`VERSION`, chạy binary → hiển thị đúng số phiên bản ghi trong `VERSION`.
- **SC-002**: Đổi số trong `VERSION`, build lại, không sửa file Go nào khác — binary phản ánh đúng số mới.

## Giả định

- Không cần tích hợp CI thật (dự án hiện chưa có pipeline CI chạy build) — chỉ cần script sẵn sàng để CI tương lai dùng được, theo đúng mô tả hạng mục.
- Giá trị semver ban đầu chọn `0.1.0` (dự án đang ở giai đoạn thi công, chưa phát hành bản `1.0.0`).

## Ngoài phạm vi

- Không làm cơ chế update/so sánh version thật (đó là các hạng mục khác trong làn `U`).
- Không sửa `build/config.yml` hay các Taskfile scaffold do `wails3 init` sinh ra (framework-managed, không chạm vào ở hạng mục Giờ=1 này) — version hiển thị trong ứng dụng desktop (title bar, info.plist...) không thuộc phạm vi, chỉ cần binary có cách tự báo cáo version qua ldflags.
