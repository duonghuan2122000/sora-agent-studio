# Spec F-07

**Mã PBI**: F-07
**Hạng mục lộ trình**: F-07

## Hạng mục lộ trình F-07: Sao chép file upload vào thư mục lưu trữ riêng (YYYY/MM)

`UploadFile` (F-05) sao chép file vào thư mục lưu trữ riêng của app (thư mục
user data, chia theo cấu trúc con `YYYY/MM/` theo thời điểm upload, tên file
đặt theo `file_id` + đuôi gốc, ví dụ `<user-data>/files/2026/12/<file_id>.xlsx`)
thay vì chỉ giữ đường dẫn gốc; các bước đọc/convert sau đó (parser,
`GetOrConvert`) dùng bản sao này — tránh mất nội dung khi người dùng xoá/di
chuyển file gốc sau khi đã upload, và cho phép xoá theo lô cả thư mục
tháng/năm sau này.

- **Phạm vi**: BE
- **Giờ**: 2
- **Phụ thuộc**: F-05 (✅)
- **Tiêu chí xong**: cột `files` lưu đường dẫn bản sao dạng `YYYY/MM/<file_id>.<ext>`
  (không phải đường dẫn gốc); unit test xoá file gốc ngay sau `UploadFile`,
  convert/đọc lại vẫn thành công; upload 2 file ở 2 tháng khác nhau (giả lập
  thời gian) → nằm ở 2 thư mục con `YYYY/MM/` khác nhau; file cũ không còn
  tham chiếu bị dọn khi xoá bản ghi `files` tương ứng.

Phạm vi chỉ gồm đúng hạng mục này. Không thêm IPC xoá file mới — chỉ thêm
`files.Repository.Delete` (dùng nội bộ/ cho hạng mục xoá file sau này) để thoả
tiêu chí "dọn bản sao khi xoá bản ghi".

Không có điểm `[CẦN LÀM RÕ]`.
