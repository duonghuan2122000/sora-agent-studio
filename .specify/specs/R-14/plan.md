# Plan — R-14 (chế độ gọn)

## File liên quan (chỉ đọc, không sửa)

- `app/ui/src/views/HoiDapView.vue` — `openFilePicker()`, `onFileInputChange()`, `<input type="file">` dòng ~344-350.
- `app/core/main.go` — options Wails (`wails.Run`), không có `OnBeforeClose`.
- `app/core/app.go` — struct `App`, `startup()`, không có window-close hook nào.

## Quyết định kỹ thuật

1. **Thử tái hiện trước khi đoán nguyên nhân** (đúng yêu cầu điều tra của task): chạy `xvfb-run wails build` trong `app/core`.
2. Build thất bại ở bước compile Go vì thiếu `webkit2gtk-4.0` (pkg-config không tìm thấy `.pc` file) → môi trường cloud **không có** GTK/WebKitGTK thật, không cài được qua apt trong phiên không có mạng cấp quyền cài hệ thống. Không thể build ra binary Wails thật, nên không có cách chạy `xvfb-run wails dev` và tương tác dialog chọn file để tái hiện bug.
3. Đọc code `main.go`/`app.go`: không có `OnBeforeClose`, không có handler đóng cửa sổ nào đáng ngờ. Đọc `HoiDapView.vue`: input file HTML thuần, không có gì bất thường trong `onFileInputChange`.
4. Kết luận: **không đủ bằng chứng code để xác định gốc rễ hoặc áp fix phòng ngừa có cơ sở**. Theo hướng dẫn task (mục 2d), dừng ở mức điều tra, không đoán mò sửa code, ghi rõ giới hạn môi trường vào wiki-note, đề xuất xác nhận lại trên máy thật.
5. Không đổi sang `runtime.OpenMultipleFilesDialog` vì chưa xác nhận chắc chắn gốc rễ nằm ở input HTML — đổi dialog lúc này là thay đổi rủi ro không có cơ sở.

## Rủi ro / BR liên quan

- BR liên quan: hành vi đính kèm file trong Hỏi đáp (F-06, M-06) — không được đổi khi chưa sửa gì.
- Rủi ro môi trường: cloud session không có display thật + thiếu gói `webkit2gtk-4.0` → không build được app Wails thật để test GUI, đã ghi nhận trong `wiki/pages/moi-truong-thi-cong.md` (giới hạn chung, không phải riêng R-14).
