# Đặc tả tính năng: Khung dự án Wails (Go + Vue)

**Mã PBI**: N-01
**Hạng mục lộ trình**: N-01
**Ngày tạo**: 2026-12-27
**Trạng thái**: Nháp

## Mô tả tổng quan

Tạo khung mã nguồn ứng dụng desktop Sora Agent Studio: một phần lõi (Go) và một phần giao diện (Vue + TypeScript) nằm đúng vị trí đã thống nhất trong tài liệu công nghệ. Đây là nền để mọi hạng mục sau (cơ sở dữ liệu, hợp đồng IPC, giao diện) có chỗ đặt code, nhưng chưa có tính năng nghiệp vụ nào hiển thị cho người dùng cuối.

## Kịch bản & luồng người dùng

### Luồng chính
Lập trình viên clone repo, chạy lệnh build và chạy thử; ứng dụng khởi động được với cửa sổ trống, thoát sạch, không lỗi.

### Kịch bản chấp nhận
1. Thư mục `app/core` là một Go module, có cấu trúc `internal/` và `pkg/` theo tài liệu kiến trúc.
2. Thư mục `app/ui` là ứng dụng Vue + Vite + TypeScript, có `src/components`, `src/views`, `src/styles`, `src/shared` theo tài liệu kiến trúc.
3. Build production của ứng dụng (mục tiêu Linux) hoàn tất không lỗi.
4. Chạy chế độ phát triển trên màn hình ảo khởi động được và thoát sạch, log không có lỗi nghiêm trọng.

### Trường hợp biên
- Thư mục `app/core/internal` và `app/core/pkg` còn trống (chưa có file Go): vẫn phải build được, không tạo file giả để qua kiểm tra.
- Các thư mục placeholder `.gitkeep` hiện có trong `app/` được thay thế bằng cấu trúc thật, không để sót file rác.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI có `app/core` là Go module với tên module khai báo rõ ràng và phiên bản Go đang dùng trong môi trường thi công.
- **FR-002**: Hệ thống PHẢI có `app/ui` là ứng dụng Vue 3 + TypeScript (strict) chạy bằng Vite.
- **FR-003**: Cấu hình Wails PHẢI liên kết đúng `app/core` (backend) và `app/ui` (frontend), không để đường dẫn mặc định của template.
- **FR-004**: Lệnh build production (Linux) PHẢI hoàn tất với mã thoát 0.
- **FR-005**: Chế độ phát triển PHẢI khởi động được trên màn hình ảo và thoát sạch khi dừng.
- **FR-006**: Cấu trúc thư mục PHẢI khớp mục 2 của tài liệu công nghệ; không thêm lớp, tên thư mục hoặc tính năng nào ngoài phạm vi.

## Tiêu chí thành công

- **SC-001**: Một lệnh build duy nhất chạy từ thư mục gốc repo hoàn tất trong thời gian hợp lý (dưới 5 phút trên môi trường thi công) và báo thành công.
- **SC-002**: Ứng dụng khởi động trên màn hình ảo, không có lỗi trong 30 giây đầu, dừng bằng tín hiệu thoát mà không treo.
- **SC-003**: Cấu trúc thư mục khớp 100% với sơ đồ ở tài liệu công nghệ mục 2.

## Thực thể chính

Không có. Hạng mục này không đụng dữ liệu nghiệp vụ.

## Giả định

- Môi trường thi công là Linux, không có màn hình thật; kiểm tra khởi động dùng màn hình ảo (theo `docs/cong-nghe.md` mục 0).
- Build Windows/macOS không được kiểm chứng trong hạng mục này (ghi rõ trong bằng chứng).
- Template Vue + TypeScript của Wails là nguồn khởi tạo; các thay đổi sau khởi tạo chỉ để khớp cấu trúc đã chốt.
- Chưa cài thư viện UI ngoài; chưa cấu hình lint/test chi tiết (thuộc N-06).

## Ngoài phạm vi

- Cơ sở dữ liệu SQLite và migration (N-02).
- Hợp đồng event và type dùng chung (N-03, N-04).
- SCSS nền và layout (N-05, N-07).
- Đóng gói và build Windows/macOS (X-03).
