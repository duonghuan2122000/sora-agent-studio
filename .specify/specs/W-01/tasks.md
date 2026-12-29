# Danh sách task: W-01

- [x] T001 Đọc `app/core/main.go` và liệt kê các trường `options.App` đang dùng
- [x] T002 Liệt kê các hàm `runtime.*` đang gọi trong `app/core/app.go` (EventsEmit, OpenMultipleFilesDialog, SaveFileDialog)
- [x] T003 Liệt kê các method bind trong `app/core/app.go` (ListConnections … Greet) cần giữ hợp đồng IPC
- [ ] T004 Đối chiếu từng mục T001–T003 với migration guide v3 đầy đủ (`https://v3.wails.io/migration/v2-to-v3/`) — **bị chặn: trang trả 403**
- [x] T005 Ghi `checklist-migration.md` với trạng thái `đã xác nhận` / `chưa xác nhận` cho từng mục
- [ ] T006 Kiểm tra checklist: không có mục `đã xác nhận` thiếu nguồn; mọi mục FR-001..FR-005 có nội dung
- [ ] T007 Bằng chứng: lưu `evidence/` (ảnh không cần — chỉ có tài liệu) + tóm tắt số mục đã/chưa xác nhận
