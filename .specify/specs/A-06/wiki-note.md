# A-06 — Chỉ số nổi bật tự động cho file Excel

- Đã làm: IPC mới `App.AnalyzeHighlights(fileID int64) (types.HighlightResult, error)` — lấy `.md`
  qua `GetOrConvert` (D-04), build prompt yêu cầu LLM trả JSON `{"cards":[{label,value,note}]}`,
  gọi `llm.Chat` (kết nối mặc định, làn S), parse JSON kết quả. Không cache — mỗi lần gọi (kể cả
  nút "Phân tích lại") đều hỏi lại model.
- File code chính:
  - `app/core/internal/analysis/highlight.go` — `BuildHighlightPrompt`, `ParseHighlightResult`
    (tự bóc code fence ```json nếu LLM lỡ bọc).
  - `app/core/app.go` — method `AnalyzeHighlights`.
  - `app/core/pkg/types/types.go` / `app/ui/src/shared/types.ts` — thêm `HighlightCard`,
    `HighlightResult`.
  - `app/ui/src/composables/useHighlights.ts` — composable gọi IPC, state `cards/loading/error`.
  - `app/ui/src/views/HoiDapView.vue` — nối panel "Chỉ số nổi bật" (UI tĩnh từ M-04) với dữ liệu
    thật: tìm file Excel mới nhất đã nạp xong (`ext === 'XLSX' && status === 'done'`) trong
    `sessionFiles`, gọi `analyze(fileId)` khi mở panel (toggle header hoặc link trong câu trả
    lời) và khi bấm "Phân tích lại".
  - `app/ui/wailsjs/go/main/App.d.ts` / `App.js` — thêm tay binding `AnalyzeHighlights` (cùng
    cách ExportMarkdownFile ở D-05, vì chưa generate lại thật).
- Quyết định/quy tắc mới:
  - Không ghép context bằng delimiter của A-07 (A-07 chưa merge) — A-06 tự ghép prompt đơn giản
    trong `BuildHighlightPrompt`, sẽ đổi lại nếu A-07 merge và có helper chung phù hợp.
  - Không đụng `App.SendMessage` — A-06 là IPC/luồng riêng, tránh xung đột với M-10.
  - Panel chỉ hiện dữ liệu khi có ít nhất 1 file Excel `done` trong phiên; chưa có → thông báo
    "Chưa có file Excel nào trong phiên để phân tích." thay vì gọi IPC với fileId không hợp lệ.
- Trang wiki nên cập nhật: `wiki/pages/kien-truc-ky-thuat.md` (IPC method mới + contract
  `HighlightResult`), `wiki/pages/nghiep-vu-cot-loi.md` (nhóm "phân tích" — chỉ số nổi bật Excel
  nay là dữ liệu thật, không còn mock).
- Bằng chứng: `.specify/specs/A-06/evidence/test-run.log` (go build/test, golangci-lint,
  vue-tsc, eslint, vitest).
- Lưu ý: `app/ui/src/views/HoiDapView.spec.ts` có 1 test thất bại
  (`hiện panel "Chỉ số nổi bật" khi bấm link trong câu trả lời`) — đã xác nhận lỗi này **có
  sẵn trước khi làm A-06** (mock `sendMessageMock.mockResolvedValue(reply)` sai hình dạng so
  với `ChatReply` thật, không liên quan tới thay đổi của A-06), không sửa vì ngoài phạm vi.
