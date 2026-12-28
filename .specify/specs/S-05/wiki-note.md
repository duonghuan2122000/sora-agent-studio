# Wiki note — S-05: Nút "Tải danh sách model"

- Đã làm: IPC `ListRemoteModels(connectionDraft)` gọi `GET {base_url}/models` chuẩn
  OpenAI-compatible, parse cả 2 dạng (`data[].id` OpenAI, `models[].name` kiểu Ollama tối giản).
  FE: nút "Tải danh sách model" cạnh "Kiểm tra kết nối" ở tab Model & Provider, đổ kết quả vào
  bảng editable (mã model, tên hiển thị sửa được), nút "Chọn" set làm model mặc định của kết nối.
- File code chính:
  - `app/core/internal/connections/connections.go` — `buildModelsRequest` (dùng chung với
    `TestConnection`), `ListRemoteModels`/`listRemoteModelsWithClient`.
  - `app/core/pkg/types/types.go` ↔ `app/ui/src/shared/types.ts` — type `RemoteModel {id, displayName}`.
  - `app/core/app.go` — binding `ListRemoteModels`.
  - `app/ui/src/composables/useConnections.ts` — `listRemoteModels`.
  - `app/ui/src/views/CaiDatView.vue` — nút + bảng model editable.
  - `app/ui/wailsjs/go/main/App.{js,d.ts}` — bindings thủ công (file "generated" nhưng dự án
    đang maintain tay, không chạy được `wails generate` trong môi trường cloud không GUI).
- Quyết định/quy tắc mới: chưa lưu nhiều model/kết nối vào DB — chỉ chọn 1 model làm
  `defaultModelId` như field đã có từ S-01..S-04 (ngoài phạm vi: bảng model riêng theo kết nối).
- Trang wiki nên cập nhật: `wiki/pages/kien-truc-ky-thuat.md` (không đổi kiến trúc, chỉ thêm ví dụ
  IPC mới); `wiki/pages/lo-trinh-va-lan.md` (đánh dấu S-05 xong khi `/sora-new-features` gộp kết quả).
- Lưu ý: `npm run build`/`wails build` đang lỗi từ trước (SCSS mixin thiếu ở `sora-button.scss`),
  không liên quan tới S-05 — đã xác nhận lỗi tồn tại trên code gốc trước khi sửa.
