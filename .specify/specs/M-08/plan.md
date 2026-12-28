# Kế hoạch triển khai: M-08 — Hỏi đáp tự do nối LLM thật

## File thêm/sửa

- `app/core/internal/llm/llm.go` (mới): `ChatMessage{Role, Content}`, `Chat(conn types.ModelConnection, messages []ChatMessage) (string, error)` — POST `{baseUrl}/chat/completions` (chuẩn OpenAI), parse `choices[0].message.content`.
- `app/core/internal/llm/llm_test.go` (mới): test với `httptest.Server` giả lập — thành công, HTTP lỗi, JSON hỏng.
- `app/core/internal/connections/connections.go`: thêm `ErrNoDefault`, method `GetDefault() (types.ModelConnection, error)`.
- `app/core/internal/connections/connections_test.go`: test `GetDefault` (có/không có mặc định).
- `app/core/app.go`: thêm IPC `SendMessage(conversationID int64, content string) (types.Message, error)` — lưu message user (tạo conversation nếu `conversationID == 0`, tái dùng helper hiện có), lấy kết nối mặc định, dựng lịch sử từ `GetConversation`, gọi `llm.Chat`, lưu message assistant, trả về message assistant.
- `app/core/app_test.go` (mới, `package main`): test use-case `SendMessage` với DB in-memory + connections repo + httptest server giả lập model — gửi/nhận thành công, lỗi khi không có kết nối mặc định.
- `app/ui/src/composables/useChat.ts` (mới): gọi `SendMessage` qua wailsjs binding (`../../wailsjs/go/main/App`), quản lý `messages`, `sending`, `error`.
- `app/ui/src/composables/useChat.spec.ts` (mới): test composable, mock module `wailsjs/go/main/App`.
- `app/ui/src/views/HoiDapView.vue`: thay `messages`/`modelOptions` mock bằng `useChat()` thật; input bar bind `v-model`, nút gửi gọi `send()`, hiển thị lỗi (dùng text đơn giản, không cần `ChatErrorCard` — nằm ở X-02).
- `app/ui/src/views/HoiDapView.spec.ts`: cập nhật test cho luồng gửi/nhận qua composable mock.

## Quyết định kỹ thuật chính

- Dùng lại đúng pattern `buildModelsRequest`/`testConnectionWithClient` của `connections.go` (header auth `Authorization: Bearer` hoặc `x-api-key`) cho request `/chat/completions`, tránh trùng lặp qua helper dùng chung nếu tiện, nếu không thì copy ngắn gọn 1 hàm build header trong `llm.go`.
- Không streaming (theo Giả định trong spec) — gọi đồng bộ, trả nguyên khối `content`.
- Lỗi gọi model: trả `error` lên IPC, **không** lưu message assistant; message user đã lưu trước đó vẫn giữ nguyên (đáp ứng kịch bản chấp nhận #2).
- `conversationId == 0` dùng chung logic tạo conversation đã có trong `App.SaveMessage` (cắt title 80 ký tự) — gọi lại helper nội bộ thay vì viết lại.

## Điểm rủi ro / BR liên quan

- BR mục 3.1 `docs/nghiep-vu.md`: tích hợp LLM API thật, lưu lịch sử SQLite — đã có nền từ M-07/S-02/S-08.
- Rủi ro: model trả lỗi/timeout — xử lý bằng `error` message rõ ràng, không che giấu.
- Rủi ro: `DefaultModelID` rỗng → vẫn gửi field `model` rỗng, provider tự báo lỗi, không cần validate thêm ở BE (giữ tối giản).

Xem `tasks.md` cho danh sách task thi công.
