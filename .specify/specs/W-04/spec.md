# Đặc tả tính năng: Cập nhật tài liệu sau migrate Wails v3

**Mã PBI**: W-04
**Hạng mục lộ trình**: W-04
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

`W-01`–`W-03` đã migrate toàn bộ `app/core`/`app/ui` từ Wails v2 sang v3. Các tài liệu hướng dẫn (`CLAUDE.md`, `docs/cong-nghe.md`, `wiki/pages/kien-truc-ky-thuat.md`) vẫn còn câu lệnh build/dev và một số đoạn mô tả kiến trúc hiện tại theo API/CLI Wails v2 cũ. Cần sửa lại để không còn chỗ nào nói Wails v2 là quyết định/kiến trúc hiện hành, và lệnh build/dev ghi trong tài liệu chạy đúng với CLI `wails3`.

## Kịch bản & luồng người dùng

### Luồng chính
Người đọc tài liệu (thành viên dự án hoặc phiên Claude Code sau) làm theo đúng hướng dẫn build/lint/test trong `CLAUDE.md` và không bị dẫn sai sang lệnh/API Wails v2 đã không còn dùng.

### Kịch bản chấp nhận
1. `CLAUDE.md` mục "Build/lint/test" liệt kê đúng lệnh `wails3 build`/`xvfb-run wails3 dev` (không còn `wails build`/`wails dev` v2).
2. `docs/cong-nghe.md` không còn câu nào khẳng định "method binding gốc của Wails v2" hay "giữ nguyên Wails v2" là kiến trúc/quyết định hiện tại — đoạn mô tả kiến trúc Core↔UI hiện tại phải nói đúng Wails v3.
3. `wiki/pages/kien-truc-ky-thuat.md`: đoạn ghi chú "Cập nhật quyết định (2026-12-29...)" đã có từ `W-01` tiếp tục đúng; các đoạn khác còn mô tả hiện trạng theo v2 (binding `wailsjs` tay, method bind "gốc Wails v2") được cập nhật khớp hiện trạng thật sau `W-03` (`app/ui/bindings/`, `@wailsio/runtime`).
4. `scripts/` được rà soát — hiện chỉ có `.gitkeep`, không có script nào gọi `wails` v2 trực tiếp nên không cần sửa gì ở đây; ghi chú việc đã rà soát.

### Trường hợp biên
- Các đoạn trong `docs/cong-nghe.md` ghi lại **lịch sử quyết định đã qua** (ví dụ ghi chú kết quả build/test thật đã làm ở `N-01`/`X-03` với Wails v2) không bị coi là "quyết định hiện tại" — giữ nguyên làm hồ sơ lịch sử, chỉ cần không để người đọc hiểu nhầm đó là trạng thái bây giờ (có thể thêm ghi chú ngắn nói rõ đây là lịch sử, đã migrate sang v3 ở làn `W`).

## Yêu cầu chức năng

- **FR-001**: `CLAUDE.md` PHẢI dùng `wails3 build` và `xvfb-run wails3 dev` ở mục hướng dẫn build/dev, không còn lệnh `wails`/`wails dev` v2.
- **FR-002**: Đoạn mô tả kiến trúc giao tiếp Core↔UI hiện tại trong `docs/cong-nghe.md` và `wiki/pages/kien-truc-ky-thuat.md` PHẢI phản ánh đúng Wails v3 (`application.New`/`RegisterService`, binding sinh vào `app/ui/bindings/`, event qua `@wailsio/runtime`), không còn nói v2 là hiện trạng.
- **FR-003**: Không được xoá các đoạn ghi chú lịch sử thi công (quyết định/khó khăn đã gặp ở các hạng mục cũ) — chỉ sửa phần khẳng định sai về hiện trạng, giữ nguyên giá trị tư liệu lịch sử.
- **FR-004**: Rà soát thư mục `scripts/` — nếu có script gọi `wails` v2 trực tiếp thì cập nhật sang `wails3`; nếu không có (hiện chỉ `.gitkeep`) thì không cần sửa.

## Tiêu chí thành công

- **SC-001**: Tìm kiếm chuỗi "Wails v2"/"wails v2" trong `CLAUDE.md`, `docs/cong-nghe.md`, `wiki/pages/kien-truc-ky-thuat.md` chỉ còn xuất hiện trong đoạn văn rõ ràng gắn nhãn là lịch sử (ví dụ trong ngoặc "(lịch sử, trước W-01)"), không còn chỗ nào đọc như đang mô tả hiện trạng/quyết định bây giờ.
- **SC-002**: Mọi lệnh build/dev ghi trong `CLAUDE.md` chạy được đúng với CLI `wails3` đã cài (đối chiếu lại với kết quả thật đã verify ở `W-02`/`W-03`, không chạy lại từ đầu).

## Giả định

- Không cần sửa `docs/nghiep-vu.md` — tài liệu đó không nhắc công nghệ Wails.
- `docs/lo-trinh.md`/`docs/lo-trinh-v2.md` không thuộc phạm vi (lộ trình tự ghi trạng thái qua mã `✅`/`🚧`, không cần sửa câu chữ Wails).

## Ngoài phạm vi

- Không sửa code `app/core`/`app/ui` (đã xong ở `W-02`/`W-03`).
- Không viết lại toàn bộ `wiki/pages/kien-truc-ky-thuat.md` — chỉ sửa đúng các đoạn nói sai hiện trạng.
