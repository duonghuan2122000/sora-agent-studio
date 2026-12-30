# Kế hoạch triển khai: G-01

## File sẽ sửa

- `app/ui/src/components/AppShell.vue` — thêm khối "File trong phiên này" vào sidebar chung, dưới "Lịch sử hội thoại", gọi riêng `useSessionFiles()` (đã export sẵn `files`), chỉ hiện khi route hiện tại là `/hoi-dap` (tái dùng cùng pattern điều kiện route mà `G-02` sẽ áp dụng cho khối Lịch sử hội thoại; ở đây chỉ bọc khối file mới thêm, không đụng khối Lịch sử hội thoại hiện có).
- `app/ui/src/views/HoiDapView.vue` — xoá hẳn `<aside class="sora-hoi-dap__sidebar">` (cột thứ 3) và SCSS `.sora-hoi-dap__sidebar` liên quan; các chỗ dùng `sessionFiles` cho logic chat (`useChat`, `excelFile`, `doneFiles`) giữ nguyên nguyên vẹn.
- `app/ui/src/components/AppShell.spec.ts` / `app/ui/src/views/HoiDapView.spec.ts` (nếu có) — cập nhật test layout cho khớp.

## Quyết định kỹ thuật

- Gọi `useSessionFiles()` thêm 1 lần độc lập trong `AppShell.vue` để lấy `files` cho hiển thị — composable không phải singleton (mỗi lần gọi tạo `ref` + listener riêng), nhưng cả 2 instance (HoiDapView dùng cho logic chat, AppShell dùng để hiển thị) đều lắng nghe đúng event `FILE_PARSING_STARTED`/`FILE_PARSING_DONE` toàn cục nên nội dung hiển thị luôn khớp nhau — không cần sửa composable thành singleton hay truyền state qua provide/inject (tránh đổi kiến trúc chỉ để hiển thị 1 danh sách).
- Tái dùng nguyên `sora-file-chip` và cấu trúc `section-label` + `files` đã có, chỉ di chuyển vị trí trong template, không đổi props/behaviour.
- Điều kiện hiện khối file theo route dùng `router.currentRoute.value.path === '/hoi-dap'` (đã có biến `router` sẵn trong `AppShell.vue`), giống cách sẽ làm cho khối Lịch sử hội thoại ở `G-02`.

## Rủi ro / lưu ý

- Hai instance `useSessionFiles()` nghĩa là 2 cặp listener cho cùng event — chấp nhận được vì nhẹ (list nhỏ, không có side-effect nặng), không nên tối ưu thêm khi chưa cần.
- Đảm bảo khi chuyển route sang `/cai-dat` rồi quay lại `/hoi-dap`, khối file trong AppShell không bị huỷ do key thay đổi (AppShell là component bọc toàn cục, không bị remount theo route).
