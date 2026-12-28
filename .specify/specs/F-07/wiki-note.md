# Wiki note — F-07

Đã làm: `UploadFile` (F-05) giờ sao chép file nguồn vào thư mục user data
riêng của app (`<user-data>/sora-agent-studio/files/YYYY/MM/<file_id>.<ext>`)
thay vì chỉ lưu đường dẫn gốc. Cột `files.path` trỏ tới bản sao; parser và
`GetOrConvert` đọc bản sao này nên vẫn hoạt động sau khi người dùng xoá/di
chuyển file gốc.

File code chính:
- `app/core/internal/files/repository.go` — `Create(srcPath, name, fileType, storageDir)`
  copy file rồi update `path`; `Delete(id)` xoá bản ghi + dọn bản sao vật lý;
  `nowFunc` (package var) quyết định thư mục con `YYYY/MM/`.
- `app/core/app.go` — `appStorageDir()` (mới) trả về thư mục user data base;
  `UploadFile` truyền vào `files.Create`, parser dùng `rec.Path`.

Quyết định/quy tắc mới:
- Không đổi schema bảng `files` — chỉ đổi ngữ nghĩa cột `path` (giờ luôn là
  đường dẫn bản sao, không còn là đường dẫn gốc người dùng chọn).
- Thêm `files.Repository.Delete` ở tầng repository (chưa có IPC `DeleteFile`
  tương ứng) để sẵn sàng cho hạng mục xoá file sau này tái dùng, đảm bảo dọn
  file vật lý khi xoá bản ghi.

Trang wiki nên cập nhật: `wiki/pages/kien-truc-ky-thuat.md` (mục file
storage/`app/core` — cột `files.path` nay là bản sao, không phải path gốc) và
`wiki/pages/lo-trinh-va-lan.md` (F-07 chuyển ✅).
