# Wiki note — R-14

- **Đã làm**: điều tra bug "app Wails tự đóng khi hủy hộp thoại chọn file đính kèm". Không áp code fix.
- **File chính đã đọc** (không sửa): `app/ui/src/views/HoiDapView.vue` (`openFilePicker`, `onFileInputChange`, input file dòng ~344-350), `app/core/main.go`, `app/core/app.go`.
- **Kết quả điều tra**:
  - `xvfb-run wails build` trong `app/core` **thất bại ngay ở bước compile Go** vì thiếu gói hệ thống `webkit2gtk-4.0` (pkg-config không tìm thấy `.pc` file) — log ở `.specify/specs/R-14/evidence/build.log`. Môi trường cloud hiện tại không build được app Wails thật (webview WebKitGTK), nên **không có cách tái hiện** hành vi dialog/app tự đóng ở đây, kể cả về mặt build chứ chưa nói tới GUI.
  - Đọc code: `app/core/main.go` không set `OnBeforeClose`; `App` struct/`app.go` không có window-close handler nào. `HoiDapView.vue` dùng `<input type="file">` HTML thuần, `onFileInputChange` chỉ đọc `input.files` và reset `input.value` — không có xử lý sự kiện bất thường.
  - Không tìm được điểm code cụ thể nào để áp fix có cơ sở → **không sửa code**, tránh đoán mò.
- **Quyết định/quy tắc mới**: không có.
- **Đề xuất trang wiki nên cập nhật** (khi gộp batch): `wiki/pages/moi-truong-thi-cong.md` — bổ sung ghi chú rằng môi trường cloud hiện thiếu gói `webkit2gtk-4.0` nên `wails build`/`wails dev` thật sự **không build được**, không chỉ là "không có display thật" — cần cài gói này (hoặc image build khác) trước khi có thể test được bất kỳ hành vi GUI nào của Wails trong cloud, kể cả R-14.
- **Khuyến nghị**: cần người dùng xác nhận/tái hiện lại trên máy thật (Linux có đủ gói WebKitGTK, hoặc Windows/macOS) sau khi merge, vì chưa xác nhận được nguyên nhân thật.
