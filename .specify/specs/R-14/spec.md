# Spec — R-14

**Mã PBI**: R-14
**Hạng mục lộ trình**: R-14

## Mô tả

Bấm icon đính kèm file trên khung chat (`openFilePicker()` trong `HoiDapView.vue`, trigger `<input type="file">` ẩn) mở hộp thoại chọn file hệ điều hành đúng, nhưng bấm hủy/đóng hộp thoại đó làm toàn bộ app Wails tự đóng theo. Cần điều tra nguyên nhân thật rồi sửa.

## Phạm vi

FE (có thể chạm BE nếu phải đổi sang dialog Wails native). Chỉ đúng hạng mục này, không đổi hành vi F-06/M-06 (chọn file và xác nhận vẫn nạp file đúng như cũ).

## Tiêu chí xong

Bấm icon đính kèm file → hộp thoại chọn file hiện ra; bấm Hủy/Cancel hoặc đóng hộp thoại (không chọn file nào) → app vẫn mở bình thường, không tự đóng, có thể bấm lại icon để mở hộp thoại lần nữa; chọn file và xác nhận vẫn nạp file đúng như cũ.

## Điều tra (kết quả lần 1)

`xvfb-run wails build` thất bại ngay ở bước compile vì thiếu gói hệ thống `webkit2gtk-4.0` dev. Đọc code không tìm thấy điểm nghi vấn nào ở `app/core` (không có `OnBeforeClose`/window-close handler); input `<input type="file">` trong `HoiDapView.vue` là HTML thuần. Không áp code fix ở lần này.

## Cập nhật (lần 2 — đã fix)

Gói `libwebkit2gtk-4.1-dev` có sẵn trong môi trường cloud; build lại thành công bằng `xvfb-run wails build -tags webkit2_41`. Chạy thử thật qua `Xvfb` + `fluxbox` + `xdotool`: bấm icon đính kèm → dialog GTK hiện ra → Cancel/Escape → **app không tự đóng** với code cũ (input HTML) trong tổ hợp môi trường này — không tái hiện được bug gốc.

Dù vậy, theo đúng yêu cầu người dùng và tiêu chí xong của R-14, đã **chuyển hẳn sang dialog chọn file native của Wails** (`runtime.OpenMultipleFilesDialog`) thay cho `<input type="file">` HTML:

- `app/core/app.go`: thêm `App.SelectFiles() ([]string, error)`.
- `app/ui/src/composables/useSessionFiles.ts`: thêm `uploadFilePaths(paths: string[])`.
- `app/ui/src/views/HoiDapView.vue`: `openFilePicker()` gọi `SelectFiles()` IPC, xoá input HTML ẩn.
- Test cập nhật: `HoiDapView.spec.ts`, `useSessionFiles.spec.ts` (bao gồm case hủy dialog → mảng rỗng, không lỗi).

Build/test pass (`go build`, `go test`, `golangci-lint`, `vue-tsc`, `eslint`, `vitest` — xem chi tiết `wiki-note.md`). Chạy thử tương tác thật qua Xvfb/fluxbox/xdotool xác nhận: bấm icon → dialog native hiện ra, Escape → app không đóng, mở lại được.

Không đánh dấu `✅`/`🚧` trong `docs/lo-trinh.md` (chế độ `--batch`, do `/sora-new-features` gộp).
