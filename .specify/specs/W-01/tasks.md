# Danh sách task: W-01

- [x] T001 Đọc `app/core/main.go` và liệt kê các trường `options.App` đang dùng
- [x] T002 Liệt kê các hàm `runtime.*` đang gọi trong `app/core/app.go` (EventsEmit, OpenMultipleFilesDialog, SaveFileDialog)
- [x] T003 Liệt kê các method bind trong `app/core/app.go` (ListConnections … Greet) cần giữ hợp đồng IPC
- [x] T004 Đối chiếu từng mục T001–T003 với migration guide v3 đầy đủ — trang web `wails.io`/`v3.wails.io` trả 403 qua fetch tự động, lấy được bản gốc tiếng Anh qua clone `wailsapp/wails` (`docs/mpress/content/migration/v2-to-v3.md`), nội dung khớp slug `migration/v2-to-v3`
- [x] T005 Ghi `checklist-migration.md` với trạng thái `đã xác nhận` / `chưa xác nhận` cho từng mục (viết lại đầy đủ sau khi có guide)
- [x] T006 Kiểm tra checklist: mọi mục `đã xác nhận` có trích nguồn guide hoặc code cụ thể; FR-001..FR-005 đều có nội dung (mục 1–5 = FR-001/002/004, mục 2.3 = FR-003, cột Trạng thái = FR-005)
- [x] T007 Bằng chứng: không có ảnh (hạng mục chỉ ra tài liệu); bằng chứng là chính file `checklist-migration.md` — mục 7 "Tổng kết" liệt kê 25 điểm đã xác nhận, 7 điểm chưa xác nhận (để tra khi làm W-02/W-03)
