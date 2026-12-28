---
title: Màn Hỏi đáp & Cài đặt (làn M/S)
date: 2026-12-27
tags: [view, lan-m, lan-s]
sources: [lo-trinh.md, prototype/Main.dc.html, prototype/Settings.dc.html]
---

# Màn Hỏi đáp & Cài đặt (làn `M`/`S`)

Hai view chính của app, mỗi làn sở hữu file view riêng trong `app/ui/src/views/`, chỉ dùng lại component `sora-*` đã có ở [[component-library]] — xem nguyên tắc chia việc ở [[lo-trinh-va-lan]].

## Đã hoàn thành

- **M-01 — khung view Hỏi đáp** (`app/ui/src/views/HoiDapView.vue`): sidebar (nút phiên mới, "File trong phiên này", lịch sử hội thoại, user), header (tiêu đề + `sora-select` chọn model), khung chat (`sora-chat-bubble`) + input bar (`sora-textarea` + 2 `sora-button` icon-only). Toàn bộ dữ liệu mock cứng. Quyết định: sidebar của view **không lặp lại** nav Hỏi đáp/Cài đặt vì `AppShell.vue` (N-07) đã có sidebar+nav riêng bọc ngoài mọi view — chỉ giữ phần đặc thù phiên hỏi đáp.
- **S-01 — khung view Cài đặt** (`app/ui/src/views/CaiDatView.vue`): 2 tab "Model & Provider" / "Prompt & Instruction" bằng `sora-tabs`. Tab Model: danh sách kết nối mock (`sora-button` sửa/đặt mặc định/xoá) + form thêm kết nối (`sora-input` + `sora-select`). Tab Prompt: 2 `sora-textarea` (system/user prompt) + nút khôi phục/lưu. Toàn bộ mock, chưa nối IPC. Quyết định: chưa thêm bảng "Model khả dụng" (thuộc S-05) để tránh trùng lặp khi nối thật.
- **S-02 — BE model_connections** (`app/core/internal/connections/`, migration `0002_model_connections.sql`): bảng `model_connections` + unique partial index đảm bảo chỉ 1 kết nối mặc định (tầng DB) cộng logic transaction (tầng repository). IPC `ListConnections`/`SaveConnection`/`DeleteConnection`/`SetDefaultConnection` bind trực tiếp trên `App` (theo pattern `Greet` có sẵn, không có lớp service riêng trong `pkg/`). Type `ModelConnection` thêm cuối `types.go`/`types.ts`. Quyết định bảo mật: `api_key` lưu **plaintext** trong SQLite local (kèm TODO mã hoá tại rest sau) — vì DB hoàn toàn local, chưa có đồng bộ/export, đây mới là khung CRUD.
- **S-03 — nối IPC thật vào tab Model** (`app/ui/src/composables/useConnections.ts` mới + sửa `CaiDatView.vue`): tab "Model & Provider" bỏ mock, gọi `ListConnections`/`SaveConnection`/`DeleteConnection`/`SetDefaultConnection` thật qua composable. Quyết định quan trọng: môi trường cloud không có `wails` CLI nên không chạy được `wails generate module` để tự sinh binding JS — đã bổ sung thủ công 4 khai báo hàm vào `app/ui/wailsjs/go/main/App.d.ts`/`App.js` đúng format `wails generate` sẽ tạo (gọi `window['go']['main']['App']['<Method>']`); chạy generate thật sau này cho kết quả tương đương, không cần đổi composable.
- **M-07 — BE lưu lịch sử hội thoại** (`app/core/internal/history/`, migration `0004_history.sql` — đổi từ `0003` vì trùng số với migration của S-06 chạy song song): bảng `conversations`/`messages`, IPC `ListConversations`/`GetConversation`/`SaveMessage` bind trên `App`. Type `Conversation`/`Message`/`ConversationDetail` thêm cuối `types.go`/`types.ts`. Quyết định: không có IPC `CreateConversation` riêng (lộ trình không liệt kê) — `SaveMessage` tự tạo conversation mới khi `conversationId == 0` (title lấy 80 ký tự đầu nội dung), để UI chỉ cần gọi một hàm khi bắt đầu hội thoại mới.
- **S-06 — BE app_settings** (`app/core/internal/settings/`, migration `0003_app_settings.sql`): bảng key/value, IPC `GetSetting`/`SaveSetting` bind trên `App`, seed mặc định `system_prompt` khi DB rỗng. Không thêm type/event dùng chung (chỉ dùng `string` nguyên thuỷ).
- **M-02 — ContextUsageBadge** (`app/ui/src/components/ContextUsageBadge.vue`, mới, chưa prefix `sora-*` vì đặc thù view Hỏi đáp): nhận props `used`/`total`, compose lại `sora-progress` (C-07) thay vì tự vẽ; `%` = `Math.min(100, Math.round(used/total*100))`, `total<=0` → 0%. Gắn vào header `HoiDapView.vue` với mock `{used, total}`, chờ X-01 nối BE thật.
- **M-05 — SoraChatErrorCard** (`app/ui/src/components/sora-chat-error-card/`): 2 biến thể `network`/`unknown`, props `kind`/`message?`/`errorCode?` (mặc định `ERR_AGENT_0x7F`), emit `retry` + `view-detail` (biến thể `unknown`); component chỉ emit, không tự gọi lại API — nối state lỗi thật thuộc X-02.
- **S-04 — IPC TestConnection** (`app/core/internal/connections/` + bind `App.TestConnection`): gọi `GET {baseUrl}/models` (cùng endpoint S-05 sẽ dùng) với header xác thực, timeout 5s; nhận nguyên `ModelConnection` (form data FE) thay vì chỉ `id`; không throw Go error cho lỗi mạng/HTTP/timeout — gói vào `ConnectionTestResult{ok, message}` để FE hiển thị trực tiếp dưới nút "Kiểm tra kết nối" (`CaiDatView.vue`).
- **M-03 — ProcessingSteps** (`app/ui/src/components/ProcessingSteps.vue`, không prefix `sora-*` — component nghiệp vụ khối chat): props `steps: {label, status: 'done'|'doing'|'pending'}[]`, mở/thu gọn khi bấm tiêu đề, mặc định mở; tiêu đề/icon đổi theo còn bước `doing` hay không. Type khai ngay trong component vì `shared/types.ts` lúc đó chưa tồn tại — A-05 cân nhắc chuyển ra dùng chung khi nối luồng thật.
- **S-05 — IPC ListRemoteModels** (`app/core/internal/connections/`, tách `buildModelsRequest` dùng chung với `TestConnection`): gọi `GET {baseUrl}/models`, parse cả 2 dạng response (OpenAI `data[].id`, Ollama tối giản `models[].name`). Type `RemoteModel{id, displayName}` thêm cuối `types.go`/`types.ts`. FE: nút "Tải danh sách model" cạnh "Kiểm tra kết nối", đổ vào bảng editable, nút "Chọn" set `defaultModelId` của kết nối — chưa lưu nhiều model/kết nối vào bảng riêng (ngoài phạm vi).
- **S-07 — nối tab Prompt & Instruction** (`app/ui/src/composables/usePromptSettings.ts` mới): load/save `system_prompt`/`user_prompt_default` qua `GetSetting`/`SaveSetting` (S-06, generic theo key, không cần IPC riêng). Nút "Khôi phục mặc định" chỉ reset giá trị trong form về `DEFAULT_SYSTEM_PROMPT` (khớp seed migration), chưa ghi DB — người dùng vẫn phải bấm "Lưu thay đổi".
- **M-04 — Panel "Chỉ số nổi bật"** (`app/ui/src/composables/useInsightPanel.ts` mới, sửa `HoiDapView.vue`): toggle ẩn/hiện qua nút header và qua link "Xem chỉ số nổi bật →" trong bong bóng trả lời, mặc định ẩn. Quyết định: dùng composable `ref` cục bộ thay vì Pinia — `app/ui` chưa có dependency Pinia và nhu cầu chỉ là 1 boolean trong 1 view, thêm Pinia là dư thừa (xem thêm [[kien-truc-ky-thuat]]). Nút "Phân tích lại" trong panel chỉ render UI tĩnh, chưa gắn handler — A-06 sẽ nối logic gọi lại LLM.

## Lưu ý vận hành

Hai hạng mục BE chạy song song (M-07, S-06) cùng chọn số version migration `0003` (version là khoá chính trong `schema_migrations`, trùng số sẽ lỗi khi migration runner áp dụng tuần tự) — đã đổi migration của M-07 thành `0004_history.sql` khi gộp batch, trước khi merge. Bài học: khi hai hạng mục BE chạy song song cùng thêm migration mới, luôn kiểm tra lại số version sau khi cả hai agent báo xong, trước khi merge.

## Còn lại

- Làn `M`: M-06 (overlay kéo-thả), M-08 (nối LLM thật — phụ thuộc M-07 đã xong).
- Làn `S`: không còn hạng mục nào — làn `S` (Cài đặt) đã hoàn tất toàn bộ S-01…S-07.
