# Kế hoạch triển khai: Hỏi đáp theo file đã nạp (ngữ cảnh thật + các bước xử lý thật)

**Mã PBI**: A-05
**Liên kết spec**: .specify/specs/A-05/spec.md
**Ngày tạo**: 2026-12-28

## Ngữ cảnh kỹ thuật

- Go (Wails backend) `app/core/`, Vue 3 + TS (Wails frontend) `app/ui/`.
- Dùng lại nguyên trạng: `analysis.IsSmallFile`/`BuildDirectPrompt`/`BuildReferenceBlock` (A-01/A-07), `embedding.Repository{SaveChunks, FetchEmbeddings, GenerateAndSave, TopKChunks}` (A-02/A-03/A-04), `analysis.ChunkMarkdown` (A-02), `a.GetOrConvert` (D-04), `a.connections.GetDefault()`, `App.SendMessage` hiện có (M-08/M-09/M-10/X-01).
- Model dùng cho embedding: dùng `conn.DefaultModelID` của kết nối mặc định (không có field embedding model riêng trong `types.ModelConnection` — giả định đã ghi trong spec).
- Lưu trữ: SQLite hiện có, bảng `chunks`/`embeddings` đã có từ A-02/A-03, không cần migration mới. Thêm cột `file_id` không cần — đã có.
- Test: `go test ./...`, `vitest run`, `vue-tsc --noEmit`, `eslint .`, `golangci-lint run`.

## Kiểm tra theo hiến pháp dự án

Không có `.specify/memory/constitution.md` trong repo — bỏ qua bước này, tuân theo `CLAUDE.md` và `wiki/pages/kien-truc-ky-thuat.md` (tách Core/UI qua method binding Wails, type/const dùng chung một chỗ, event không hard-code chuỗi).

| Nguyên tắc | Tuân thủ? | Ghi chú |
|---|---|---|
| Core/UI tách biệt qua method binding | ✅ | Thêm 1 method mới + sửa `SendMessage`, không thêm logic hiển thị vào Go |
| Type dùng chung 1 chỗ | ✅ | `ProcessingStep` TS đã có ở `ProcessingSteps.vue`; thêm type Go tương ứng + JSON tag khớp |
| Event không hard-code chuỗi | ✅ | Thêm hằng số `ChatProcessingStep`/`CHAT_PROCESSING_STEP` vào `events.go`/`events.ts` |

## Giai đoạn 0 — Quyết định kỹ thuật

- **Quyết định**: `App.SendMessage` thêm tham số `fileID int64` (0 = không dùng file làm ngữ cảnh, giữ nguyên hành vi chat tự do hiện có).
  **Lý do**: nhất quán với `AnalyzeHighlights(fileID)` (A-06) — FE tự chọn file trong phiên và truyền vào, không suy đoán ở BE.
  **Phương án khác**: suy đoán file đang "active" ở BE qua bảng files mới nhất theo conversation — phức tạp hơn, không có khái niệm "file đang active của 1 conversation" trong schema hiện tại.

- **Quyết định**: phát tiến trình xử lý qua event Wails mới `chat:processing-step` (payload `{step: string, status: "doing"|"done"}`), FE gom thành mảng `ProcessingStep[]` cho component `ProcessingSteps.vue` đã có (M-03) nhưng chưa được dùng ở đâu.
  **Lý do**: đúng quy ước event-emit/listen của dự án (không polling), tái dùng component có sẵn.
  **Phương án khác**: trả tiến trình trong chính response `SendMessage` — không hiện được từng bước realtime trong lúc đang xử lý (chỉ có kết quả cuối).

- **Quyết định**: tránh phân tích lại (re-chunk + re-embed) file lớn đã hỏi trước đó bằng cách kiểm tra đã có chunk cho `fileID` chưa (`SELECT COUNT(*) FROM chunks WHERE file_id = ?`via method mới `embedding.Repository.HasChunks(fileID)`), chỉ chunk+embed khi chưa có.
  **Lý do**: đáp ứng FR-007, đơn giản hơn so sánh nội dung file đã đổi hay chưa (file đã nạp là bất biến sau khi convert xong, không có luồng sửa file).
  **Phương án khác**: luôn chunk lại mỗi câu hỏi — vi phạm FR-007, tốn kém không cần thiết.

## Giai đoạn 1 — Thiết kế

### Mô hình dữ liệu

Không thêm bảng/cột mới. Dùng lại `chunks`/`embeddings` (A-02/A-03). Thêm struct Go `types.ProcessingStepEvent{Step string, Status string}` (JSON: `step`, `status`) ↔ TS `ProcessingStepEvent` trong `shared/types.ts` (khớp field của `ProcessingStep`/`ProcessingStepStatus` đã có ở `ProcessingSteps.vue`, chuyển lên `shared/types.ts` để dùng chung thay vì định nghĩa cục bộ trong component).

### Hợp đồng IPC/Event (nội bộ, không public API)

- `App.SendMessage(conversationID int64, content string, fileID int64) (types.ChatReply, error)` — đổi chữ ký, FE mọi nơi gọi phải truyền thêm `fileID` (0 nếu không chọn file).
- Event `events.ChatProcessingStep` = `"chat:processing-step"` — Go `runtime.EventsEmit(a.ctx, events.ChatProcessingStep, types.ProcessingStepEvent{...})` tại từng mốc xử lý trong `SendMessage` khi `fileID != 0`; không emit gì khi `fileID == 0` (giữ nguyên chat tự do, không hiện khối bước xử lý — FR-006).
  - Nhánh file nhỏ: `"Đọc nội dung file"` (doing → done), `"Soạn câu trả lời"` (doing → done khi có kết quả LLM).
  - Nhánh file lớn: `"Đọc nội dung file"`, `"Tìm đoạn liên quan"` (doing → done, bọc luôn bước chunk+embed nếu chưa có), `"Soạn câu trả lời"`.
- FE: `useChat.ts` lắng nghe event này qua `EventsOn` khi `sending=true`, gom vào `ref<ProcessingStep[]>`, reset khi bắt đầu câu hỏi mới; `HoiDapView.vue` render `<ProcessingSteps :steps="processingSteps" />` phía trên tin nhắn đang chờ, ẩn khi không có bước nào (mảng rỗng).

### Kịch bản khởi động nhanh (quickstart)

1. Mở app, vào màn Hỏi đáp, nạp 1 file Excel/Word/PDF nhỏ.
2. Chọn file đó làm ngữ cảnh (dropdown/chip chọn file, thêm mới ở FE), hỏi một câu về nội dung file → thấy khối "Đọc nội dung file" → "Soạn câu trả lời" chạy qua, câu trả lời đúng nội dung file.
3. Nạp 1 file dài hơn ngưỡng nhỏ (hoặc hạ ngưỡng tạm thời khi test), hỏi câu liên quan tới một đoạn cụ thể → thấy thêm bước "Tìm đoạn liên quan", câu trả lời đúng đoạn đó.
4. Hỏi câu thứ hai về cùng file lớn → không thấy delay/gọi lại embedding toàn file (kiểm bằng log/test đơn vị `HasChunks`).
5. Bỏ chọn file, hỏi câu bất kỳ → không hiện khối bước xử lý, trả lời như chat tự do bình thường.

## Cấu trúc dự án dự kiến

- Sửa: `app/core/app.go` (`SendMessage` thêm `fileID`, logic chọn nhánh nhỏ/lớn + emit step), `app/core/app_test.go`.
- Thêm: `app/core/internal/embedding/has_chunks.go` (hoặc thêm method vào `embedding.go`) — `HasChunks(fileID int64) (bool, error)`; `embedding/has_chunks_test.go` hoặc thêm vào `embedding_test.go`.
- Sửa: `app/core/pkg/events/events.go` (+`ChatProcessingStep`), `app/core/pkg/types/types.go` (+`ProcessingStepEvent`).
- Sửa: `app/ui/src/shared/events.ts` (+`CHAT_PROCESSING_STEP`), `app/ui/src/shared/types.ts` (+`ProcessingStepEvent`, có thể tái dùng tên `ProcessingStep`/`ProcessingStepStatus` chuyển từ `ProcessingSteps.vue` sang đây).
- Sửa: `app/ui/src/components/ProcessingSteps.vue` (import type từ `shared/types.ts` thay vì khai báo cục bộ, nếu chuyển).
- Sửa: `app/ui/src/composables/useChat.ts` (thêm `fileID` tham số cho `send`, state `processingSteps`, lắng nghe event).
- Sửa: `app/ui/src/views/HoiDapView.vue` (UI chọn file làm ngữ cảnh câu hỏi tiếp theo — tái dùng danh sách từ `useSessionFiles`; render `ProcessingSteps`).
- Sửa tay: `app/ui/wailsjs/go/main/App.{d.ts,js}` (chữ ký `SendMessage` thêm `fileID`).
- Test bằng chứng: `.specify/specs/A-05/evidence/`.

## Rủi ro & ngoại lệ có lý do

- Đổi chữ ký `SendMessage` là breaking change cho mọi nơi gọi (`useChat.ts`, test) — phải sửa đồng bộ toàn bộ caller trong cùng PR, không để sót (grep `SendMessage(` trước khi coi là xong).
- `App.SendMessage` đã qua 4 lượt sửa (M-09/X-01/M-10 + nay A-05) — đọc kỹ bản hiện tại trước khi sửa, giữ nguyên toàn bộ logic system_prompt/trim history/ContextUsage đã có, chỉ chèn thêm nhánh file.
- Dùng `conn.DefaultModelID` làm model embedding (không có model embedding riêng) — nếu provider không hỗ trợ `/embeddings` với model đó, `FetchEmbeddings` trả lỗi rõ ràng (đã có), chấp nhận rủi ro này ở phạm vi hạng mục, không tự thêm cấu hình model embedding riêng (ngoài phạm vi theo spec).
