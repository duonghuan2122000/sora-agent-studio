# R-13 — wiki note (--batch)

**Đã làm**: Bỏ option tường minh `{ value: '', label: 'Không dùng file (chat tự do)' }` khỏi
`fileContextOptions` trong `app/ui/src/views/HoiDapView.vue`. Dropdown `sora-select` ở thanh nhập
liệu giờ chỉ `v-if="doneFiles.length > 0"` (ẩn hẳn khi chưa có file `done` nào), và khi hiện chỉ
liệt kê tên các file đã nạp xong.

**File code chính**: `app/ui/src/views/HoiDapView.vue` (thêm `doneFiles` computed, sửa
`fileContextOptions`, thêm `v-if` cho `sora-select`).

**Quyết định/quy tắc mới**: Chọn phương án "ẩn hẳn dropdown khi chưa có file `done`" (ít rủi ro,
ít thay đổi scope hơn so với luôn hiện dropdown rỗng). Hành vi logic giữ nguyên: `selectedFileId`
mặc định `''` → `submit()` vẫn gửi `fileID = 0` (chat tự do) dù dropdown không hiển thị.

**Test**: thêm 2 test trong `app/ui/src/views/HoiDapView.spec.ts`:
- chưa nạp file nào → dropdown ẩn (`.sora-hoi-dap__file-context-select` không tồn tại).
- đã nạp 1 file xong → dropdown chỉ có 1 option (tên file), không còn option "chat tự do".

**Trang wiki nên cập nhật**: `wiki/pages/prototype-ui.md` (mô tả dropdown ngữ cảnh ở màn Hỏi đáp)
và `wiki/pages/nghiep-vu-cot-loi.md` nếu có mô tả hành vi chọn file ngữ cảnh.
