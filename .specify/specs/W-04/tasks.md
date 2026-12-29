# Danh sách task: W-04

- [x] T001 Sửa `CLAUDE.md` mục "Build/lint/test": đổi `wails build`/`xvfb-run wails dev` → `wails3 build -tags gtk3`/`xvfb-run wails3 dev`
- [x] T002 Sửa `docs/cong-nghe.md` dòng 27/31: gắn nhãn lịch sử rõ ràng cho đoạn "Hiện trạng áp dụng (từ S-02)" nói method bind v2/binding tay, trỏ sang `W-03` cho hiện trạng thật (`app/ui/bindings/`)
- [x] T003 Sửa `docs/cong-nghe.md` dòng 123 (bảng tổng hợp): đổi mô tả "Method binding gốc của Wails v2" → mô tả đúng Wails v3 hiện tại
- [x] T004 Sửa `docs/cong-nghe.md` đoạn N-01/X-03 (dòng ~7-13): thêm ghi chú ngắn đây là lịch sử trước khi migrate (làn `W`), không phải cách build hiện tại
- [x] T005 Sửa `wiki/pages/kien-truc-ky-thuat.md` dòng 54/81/143 và mục "Binding `wailsjs` tay vs generate thật": cập nhật khớp hiện trạng sau `W-03`, gắn nhãn lịch sử cho phần còn lại
- [x] T006 Rà soát `scripts/` (`ls scripts/`) — xác nhận chỉ có `.gitkeep`, không có script gọi `wails` v2, không cần sửa
- [x] T007 Chạy `grep -rn "wails v2\|Wails v2" CLAUDE.md docs/cong-nghe.md wiki/pages/kien-truc-ky-thuat.md` xác nhận mọi kết quả còn lại đều gắn nhãn lịch sử rõ ràng
- [x] T008 Ghi bằng chứng (kết quả rà soát T006/T007 + diff tóm tắt) vào `.specify/specs/W-04/evidence/summary.md`
