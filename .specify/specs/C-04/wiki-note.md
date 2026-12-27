# C-04 — sora-file-chip + sora-dropzone

Trạng thái: ✅ xong (chạy chế độ `--batch`, chưa cập nhật `docs/lo-trinh.md` / `wiki/` — cần đồng bộ thủ công sau).

## Việc đã làm

- `app/ui/src/components/sora-file-chip/` — component hiển thị 1 file đã chọn/đã gắn: icon theo phần mở rộng (`pdf`/`docx`/`xlsx`...), tên file, dung lượng (`sizeLabel`), nút xoá tuỳ chọn (`removable`, emit `remove`). Props: `name`, `sizeLabel`, `ext`, `removable`.
- `app/ui/src/components/sora-dropzone/` — vùng kéo-thả file: emit `drop` (payload `File[]` lấy từ `DragEvent.dataTransfer.files`) và `files-selected` (payload `File[]` từ `<input type="file" multiple>` khi bấm "chọn file từ máy"). Có state `--active` khi đang kéo file qua vùng thả. Chỉ UI — chưa validate loại file, chưa upload/xử lý nghiệp vụ (đúng phạm vi C-04).
- Style khớp `prototype/Components.dc.html` phần `sora-file-chip / sora-dropzone` (màu icon theo loại file, viền nét đứt dropzone).
- Test Vitest: giả lập `drop` event (mock `dataTransfer.files`) và `change` trên input file, kiểm tra payload đúng theo file đã liệt kê trong request.

## Thay đổi ngoài phạm vi component (cần thiết để pass lint)

- `app/ui/eslint.config.js`: thêm `languageOptions.globals: globals.browser` (dùng package `globals`, đã có sẵn transitive, nay khai báo chính thức trong `devDependencies`). Lý do: cấu hình ESLint cũ (từ N-06) chưa khai báo global DOM (`File`, `HTMLInputElement`, `DragEvent`...), nên bất kỳ component nào dùng type DOM trực tiếp đều fail `no-undef`. Đây là fix dùng chung cho toàn bộ `app/ui`, không riêng C-04.

## Quyết định tự chọn

- Không thêm event/type dùng chung vào `app/ui/src/shared/events.ts` / `types.ts` vì C-04 là component thuần UI, giao tiếp qua Vue emit nội bộ (`drop`, `files-selected`, `remove`), không qua IPC Wails — không vi phạm quy ước "mọi event qua hằng số tập trung" (quy ước đó áp dụng cho event IPC core↔UI).
- Icon loại file dùng text 3-4 ký tự viết hoa (PDF/DOCX/XLS) thay vì SVG icon riêng từng loại, giữ đúng tinh thần `prototype/Components.dc.html`.

## Cần làm khi đồng bộ wiki/lo-trinh (ngoài --batch)

- Đánh dấu `✅ C-04` trong `docs/lo-trinh.md` (mục 4, dòng FE).
- Cập nhật `wiki/pages/kien-truc-ky-thuat.md` hoặc `wiki/pages/prototype-ui.md` nếu có liệt kê danh sách component `sora-*` đã xong.
