# Spec — R-14

**Mã PBI**: R-14
**Hạng mục lộ trình**: R-14

## Mô tả

Bấm icon đính kèm file trên khung chat (`openFilePicker()` trong `HoiDapView.vue`, trigger `<input type="file">` ẩn) mở hộp thoại chọn file hệ điều hành đúng, nhưng bấm hủy/đóng hộp thoại đó làm toàn bộ app Wails tự đóng theo. Cần điều tra nguyên nhân thật rồi sửa.

## Phạm vi

FE (có thể chạm BE nếu phải đổi sang dialog Wails native). Chỉ đúng hạng mục này, không đổi hành vi F-06/M-06 (chọn file và xác nhận vẫn nạp file đúng như cũ).

## Tiêu chí xong

Bấm icon đính kèm file → hộp thoại chọn file hiện ra; bấm Hủy/Cancel hoặc đóng hộp thoại (không chọn file nào) → app vẫn mở bình thường, không tự đóng, có thể bấm lại icon để mở hộp thoại lần nữa; chọn file và xác nhận vẫn nạp file đúng như cũ.

## Điều tra (kết quả)

Xem `plan.md` và `wiki-note.md` — **không tái hiện được bug trong môi trường cloud**: `xvfb-run wails build` thất bại ngay ở bước compile vì thiếu gói hệ thống `webkit2gtk-4.0` dev (`pkg-config` không tìm thấy `webkit2gtk-4.0.pc`), nên không có cách build/chạy app Wails thật (có webview WebKitGTK) để tái hiện hành vi dialog. Đây là giới hạn môi trường cloud, không phải lỗi của task.

Đọc code không tìm thấy điểm nghi vấn nào ở phía `app/core` (Go): `main.go` không set `OnBeforeClose`, không có window-close handler nào trong `App` struct (`app.go`) có thể bắt nhầm sự kiện đóng dialog. Input `<input type="file">` trong `HoiDapView.vue` là HTML thuần, không có xử lý sự kiện đặc biệt nào (`onFileInputChange` chỉ đọc `input.files` rồi reset `input.value`). Không có cơ sở code cụ thể nào để áp fix phòng ngừa — mọi thay đổi thêm `OnBeforeClose`/`event.preventDefault()` lúc này sẽ là đoán mò, không có bằng chứng.

Không áp dụng code fix. Không đánh dấu `✅`/`🚧` trong `docs/lo-trinh.md` (chế độ `--batch`).
