# S-07 — FE nối tab "Prompt & Instruction" với S-06

Đã làm: thay 2 textarea mock (system prompt, user prompt mặc định) ở tab
"Prompt & Instruction" của `CaiDatView.vue` bằng dữ liệu thật qua IPC
`GetSetting`/`SaveSetting` (đã có sẵn từ S-06). Nút "Lưu thay đổi" gọi
`SaveSetting` cho cả hai key; nút "Khôi phục mặc định" chỉ reset giá trị
system prompt trong form về hằng số gốc (chưa lưu, người dùng vẫn phải bấm
"Lưu thay đổi" để ghi xuống DB — đúng hành vi UI thông thường, không tự lưu
ngầm).

File code chính:
- `app/ui/src/composables/usePromptSettings.ts` (mới) — load/save 2 key qua IPC,
  export `DEFAULT_SYSTEM_PROMPT` khớp seed ở `0003_app_settings.sql`.
- `app/ui/src/views/CaiDatView.vue` — bỏ 2 `ref` mock, dùng composable trên;
  thêm trạng thái "Đang lưu...", thông báo lỗi/"Đã lưu." dưới 2 nút hành động.
- `app/ui/wailsjs/go/main/App.d.ts` / `App.js` — bindings `GetSetting`/`SaveSetting`
  bị thiếu (generated file chưa chạy lại `wails generate` từ S-06), đã bổ sung thủ
  công theo đúng pattern các hàm khác trong file.
- `app/ui/src/views/CaiDatView.spec.ts` — thêm mock `GetSetting`/`SaveSetting` và
  3 test case cho tab Prompt (load giá trị, lưu gọi đúng 2 key, khôi phục mặc định).

Quyết định/quy tắc mới:
- Backend `GetSetting`/`SaveSetting` đã generic theo key nên không cần thêm IPC
  method riêng cho S-07 — chỉ cần bổ sung bindings phía FE còn thiếu.
- Nút "Khôi phục mặc định" không gọi IPC — chỉ set lại giá trị trong form (giống
  hành vi form thông thường: cần "Lưu thay đổi" mới ghi DB).

Trang wiki nên cập nhật: `wiki/pages/nghiep-vu-cot-loi.md` (mục Cài đặt/Prompt),
`wiki/pages/lo-trinh-va-lan.md` (đánh dấu S-07 ✅ khi gộp vào docs/lo-trinh.md).

Kiểm tra đã chạy: `vitest run` (60/60 pass), `eslint .` (sạch), `vue-tsc --noEmit`
(sạch), `go test ./internal/...` (pass; `go build ./...` ở main package fail do
thiếu `frontend/dist` — lỗi có sẵn từ trước, cần `wails build` để sinh, không
liên quan thay đổi S-07).
