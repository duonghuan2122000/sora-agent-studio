# S-01 — Khung view Cài đặt tĩnh

Trạng thái: hoàn thành (chạy bằng `--batch`, không sửa `docs/lo-trinh.md`/`wiki/` — việc đó do batch runner tổng hợp sau).

## Việc đã làm

- Hiện thực `app/ui/src/views/CaiDatView.vue`:
  - Header + 2 tab "Model & Provider" / "Prompt & Instruction" dùng `sora-tabs` (C-05), chuyển tab bằng state cục bộ `activeTab`.
  - Tab "Model & Provider": danh sách 3 kết nối mock (default/thường/lỗi), mỗi thẻ có badge trạng thái, nút Sửa/Đặt mặc định/Xoá (`sora-button`); form "Thêm kết nối mới" dùng `sora-input` (tên, base URL, API key) + `sora-select` (header xác thực), nút "Kiểm tra kết nối"/"Lưu kết nối" — toàn bộ chưa nối IPC (S-02/S-03/S-05 sẽ nối sau). Bảng model khả dụng (load sau khi "Tải danh sách model") không mock trong S-01 vì phụ thuộc S-05 — để nguyên theo lộ trình.
  - Tab "Prompt & Instruction": 2 `sora-textarea` (system prompt có sẵn nội dung mock, user prompt mặc định rỗng với placeholder), nút "Khôi phục mặc định" và "Lưu thay đổi" (mock, S-07 sẽ nối).
  - Layout/màu/spacing bám `prototype/Settings.dc.html`, dùng biến SCSS ở `app/ui/src/styles/_variables.scss` theo BEM `sora-cai-dat__*`, `sora-connection-card__*`.
- Không tạo component `sora-*` mới — chỉ import lại `sora-tabs`, `sora-button`, `sora-input`, `sora-select`, `sora-textarea` đã có từ làn C.
- Không đụng `HoiDapView.vue` hay route (ngoài phạm vi S-01).

## Kiểm tra

- `vue-tsc --noEmit`: pass.
- `eslint .`: pass.
- `vitest run`: 15 file / 44 test pass (không có test riêng thêm cho `CaiDatView.vue` vì toàn bộ là mock UI tĩnh, không có logic nhánh/IPC mới cần assert — việc này sẽ có test khi S-03/S-05/S-07 nối dữ liệu thật).

## Quyết định tự chọn

- Không thêm bảng "Model khả dụng" (load sau khi gọi API liệt kê model) vào S-01 vì đây là phần phụ thuộc trực tiếp S-05 (`ListRemoteModels`) — thêm mock tĩnh ở đây dễ gây trùng lặp/UI lệch khi S-05 nối thật. Giữ đúng phạm vi dòng lộ trình S-01 (danh sách kết nối + form thêm kết nối mock, 2 textarea prompt mock).
