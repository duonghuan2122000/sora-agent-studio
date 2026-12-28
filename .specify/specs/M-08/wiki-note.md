# Wiki note: M-08 — Hỏi đáp tự do nối LLM thật

- Đã làm: IPC `SendMessage(conversationId, content)` (BE) gọi model mặc định qua
  `/chat/completions` (chuẩn OpenAI, không streaming) kèm toàn bộ lịch sử hội thoại làm
  ngữ cảnh, lưu message user trước / assistant sau qua repo `history` (M-07). FE
  `useChat()` composable thay toàn bộ mock của `HoiDapView` (M-01), nút gửi + Enter gọi
  IPC thật, hiện lỗi dưới khung chat khi gọi model thất bại (câu hỏi không bị mất).
- File code chính: `app/core/internal/llm/llm.go` (mới), `app/core/internal/connections/connections.go`
  (+`GetDefault`, `ErrNoDefault`), `app/core/app.go` (+`SendMessage`), `app/ui/src/composables/useChat.ts`
  (mới), `app/ui/src/views/HoiDapView.vue`, `app/ui/wailsjs/go/main/App.{d.ts,js}` (+binding `SendMessage`,
  thêm thủ công vì Wails CLI chưa chạy lại generate ở môi trường này).
- Quyết định/quy tắc mới: `llm.Chat` dùng cùng quy ước header xác thực với
  `connections.buildModelsRequest` (Authorization: Bearer hoặc x-api-key); lỗi gọi model
  không lưu message assistant nhưng message user đã lưu vẫn giữ nguyên.
- Fix phụ (chặn `make check`/`npm run build`, không phải phạm vi M-08 nhưng cần sửa để
  build được): `sora-button.scss` thiếu `@use '../../styles/mixins' as *;` nên mixin
  `flex-center` undefined — đã thêm import, không đổi style/behaviour.
- Trang wiki nên cập nhật: `wiki/pages/nghiep-vu-cot-loi.md` (mục 1 — Hỏi đáp đã có LLM
  thật, không còn mock), `wiki/pages/kien-truc-ky-thuat.md` (ghi nhận wailsjs bindings
  phải thêm thủ công khi chưa chạy `wails generate module`, và fix mixin `sora-button.scss`).
- Giới hạn đã biết (shortcut, chưa cần nâng cấp ngay): chưa streaming theo token; FE chưa
  tải lại lịch sử hội thoại cũ khi mở lại app (sidebar vẫn mock) — nằm ngoài tiêu chí xong
  của M-08 trong `docs/lo-trinh.md`, có thể làm ở hạng mục sau nếu cần SC-002 trong spec.
