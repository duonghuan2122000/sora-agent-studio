# Wiki note — R-14

## Cập nhật (lần 2 — đã fix bằng dialog native của Wails)

- **Đã làm**: build lại được app Wails thật trong cloud bằng cờ `-tags webkit2_41` (gói hệ thống `libwebkit2gtk-4.1-dev` đã có sẵn, Wails v2 hỗ trợ build tag này để dùng webkit2gtk 4.1 thay vì 4.0 mặc định). Chạy thử dưới `Xvfb` + `fluxbox` + `xdotool`/`wmctrl`: bấm icon đính kèm file → dialog GTK "Select Files" hiện ra; bấm Cancel hoặc Escape → **app không tự đóng**, vẫn thao tác được bình thường, mở lại dialog được tiếp — **không tái hiện được bug gốc với code cũ** (`<input type="file">` HTML) trong tổ hợp webkit2gtk-4.1 + fluxbox này.
- **Dù không tái hiện được, vẫn thực hiện fix theo đúng yêu cầu người dùng**: đổi hẳn sang dialog chọn file native của Wails, loại bỏ hoàn toàn `<input type="file">` HTML — tiêu chí xong của R-14 ghi rõ hướng xử lý này khi nghi vấn nằm ở WebKitGTK, và đây cũng là cách chủ động loại bỏ rủi ro dù chưa chắc tái hiện được trên mọi bản WebKitGTK/desktop thật.
- **File chính đã sửa**:
  - `app/core/app.go`: thêm `App.SelectFiles() ([]string, error)` gọi `runtime.OpenMultipleFilesDialog(ctx, runtime.OpenDialogOptions{Title: "Chọn file đính kèm"})`; trả mảng rỗng (không lỗi) khi người dùng hủy — theo đúng tài liệu https://wails.io/features/dialogs/file/.
  - `app/ui/src/composables/useSessionFiles.ts`: thêm `uploadFilePaths(paths: string[])` gọi `UploadFile` IPC trực tiếp theo path (không qua `File` object của input HTML); `uploadFiles(fileList: File[])` (vẫn dùng cho kéo-thả) nay tái dùng `uploadFilePaths`.
  - `app/ui/src/views/HoiDapView.vue`: xoá `fileInputRef`/`<input type="file">` ẩn và CSS `.sora-hoi-dap__file-input`; `openFilePicker()` giờ `await SelectFiles()` rồi gọi `uploadFilePaths(paths)` nếu có path; import `SelectFiles` từ `wailsjs/go/main/App`.
  - `app/ui/wailsjs/go/main/App.d.ts`/`.js`: Wails tự generate lại binding `SelectFiles` khi chạy `wails build -tags webkit2_41` — đã generate, không cần sửa tay.
- **Test đã cập nhật**: `HoiDapView.spec.ts` (mock `SelectFiles`, 2 test case mới: chọn file xong gọi `UploadFile`, hủy dialog trả mảng rỗng không gọi `UploadFile`/không lỗi), `useSessionFiles.spec.ts` (2 test case mới cho `uploadFilePaths`). `useFileDragOverlay`/kéo-thả giữ nguyên hành vi cũ qua `uploadFiles`.
- **Kết quả build/test**:
  - `cd app/core && xvfb-run wails build -tags webkit2_41` → **build thành công** (trước đó không có tag này thì fail vì thiếu `webkit2gtk-4.0`).
  - `go build ./...`, `go test ./...` → pass.
  - `golangci-lint run ./...` → chỉ còn các issue có sẵn từ trước (không liên quan `app.go`/R-14).
  - `vitest run` (`HoiDapView.spec.ts`, `HoiDapView.layout.spec.ts`, `useSessionFiles.spec.ts`) → 33/34 pass; 1 fail có sẵn từ trước khi đổi code (xác nhận bằng `git stash` rồi chạy lại trên code cũ — fail giống hệt, không liên quan R-14).
  - `vue-tsc --noEmit`, `eslint` (các file đã sửa) → không có lỗi mới.
  - Test tương tác thật bằng `Xvfb` + `fluxbox` + `xdotool`: bấm icon đính kèm → dialog native "Chọn file đính kèm" hiện ra; Escape → app không đóng, mở lại dialog được — xác nhận hành vi đúng tiêu chí xong của R-14.
- **Đề xuất trang wiki nên cập nhật** (khi gộp batch): `wiki/pages/moi-truong-thi-cong.md` — bổ sung: môi trường cloud **build được** app Wails thật bằng `wails build -tags webkit2_41` (gói `libwebkit2gtk-4.1-dev` có sẵn, build tag `webkit2_41` của Wails v2 dùng webkit2gtk 4.1 thay 4.0 mặc định); cũng có thể cài thêm `xdotool`/`wmctrl`/`fluxbox`/`imagemagick` (`import`) để tương tác GUI thật qua Xvfb khi cần test case dialog/cửa sổ — không chỉ chụp ảnh tĩnh.
- **Giới hạn còn lại**: không tái hiện được bug gốc trong tổ hợp môi trường cloud này (có thể do khác bản WebKitGTK/desktop thật, hoặc do thiếu window-manager/portal thật trên máy người dùng); fix đã áp dụng là thay đổi đúng hướng tiêu chí xong (chuyển sang dialog native), nhưng vẫn khuyến nghị người dùng xác nhận lại trên máy thật sau khi merge nếu còn gặp hiện tượng tương tự.
