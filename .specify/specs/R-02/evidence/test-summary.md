# Bằng chứng test R-02

- `vitest run` (app/ui): 104/105 pass. 1 fail: `hiện panel "Chỉ số nổi bật" khi bấm link trong câu trả lời` trong `HoiDapView.spec.ts` — xác nhận lỗi **đã tồn tại trước** (pre-existing), không liên quan R-02 (tái hiện được khi `git stash` tạm bỏ hết thay đổi của R-02 rồi chạy lại cùng lệnh, cùng lỗi `Cannot call trigger on an empty DOMWrapper`). Không sửa trong phạm vi hạng mục này.
- 2 test mới cho R-02 (trong `HoiDapView.spec.ts`) pass:
  - "dropdown header hiện đúng danh sách kết nối thật, chọn sẵn kết nối mặc định (R-02)"
  - "chọn kết nối khác ở dropdown header gọi SetDefaultConnection đúng id (R-02)"
- `eslint .` (app/ui): không có lỗi/cảnh báo.
- `vue-tsc --noEmit` (app/ui): pass, không lỗi.
- Log đầy đủ: `vitest-output.txt` (cùng thư mục).
