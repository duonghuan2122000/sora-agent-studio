# Index — Wiki Sora Agent Studio

Wiki tổng hợp kiến thức dự án từ `docs/` của repo, theo pattern LLM-wiki (xem schema ở [[../CLAUDE.md|CLAUDE.md]]). Đọc file này trước, chọn page liên quan rồi đọc sâu — không cần quét lại `raw/`.

## Nghiệp vụ

- [[nghiep-vu-cot-loi]] — 4 nhóm năng lực cốt lõi (hỏi đáp, đọc file, convert `.md`, phân tích), luồng nghiệp vụ tổng thể, ràng buộc & ngoài phạm vi, rủi ro (OCR PDF scan).

## Kỹ thuật

- [[kien-truc-ky-thuat]] — Wails v2 (Go+Vue), tách Core/UI qua method binding gốc của Wails (không phải lớp IPC tự viết — đính chính thuật ngữ, có so sánh với Services của Wails v3), quy ước event/type dùng chung, cấu trúc thư mục `app/core`+`app/ui`, UI component/SCSS, SQLite, parser file (Excel/Word/PDF, làn F), converter sang Markdown (làn D), IPC nạp file (F-05), cache convert + overlay kéo-thả (D-04, M-06), mã hoá dữ liệu tại rest (S-08), Hỏi đáp nối LLM thật + nạp file thật (M-08, F-06), chunk Markdown (A-02), hiển thị markdown + export file (D-05), sinh embedding cho chunk (A-03), lưu trữ bản sao file upload (F-07), truy xuất top-k chunk/RAG (A-04), spike mã hoá SQLite tại rest (X-04), hàm ước lượng token + ghép prompt file nhỏ (A-01), cập nhật hợp đồng `SendMessage` (M-09 system_prompt, X-01 ContextUsage/ChatReply, M-10 giới hạn lịch sử theo token, A-05 ngữ cảnh file + steps thật), bọc context chống prompt injection (A-07), chỉ số nổi bật Excel tự động (A-06), event `ChatProcessingStep` + component `ProcessingSteps` (A-05), thẻ lỗi thật `SoraChatErrorCard` + phân loại mạng/không xác định + retry (X-02), ghi chú binding wailsjs tay vs generate thật (X-03), quy ước composable vs Pinia, chất lượng code (lint/test), preview markdown trong chat + toggle preview/nguồn (V-01…V-03), nút tải `.md` cho mọi khối markdown kể cả AI tự sinh — `ExportMarkdownContent` (V-04, bugfix), file chip gọn + panel bên phải dùng chung với Chỉ số nổi bật (V-05), chỉ báo file kết quả `<!--sora-file:...-->` từ BE thay heuristic FE đoán ý định (V-06, hợp đồng `GeneratedFile`), log request/response gửi LLM ra file phục vụ debug (L-01), `MessageBlock`/`ParseMessageContent` đọc content tin nhắn theo cấu trúc mới lẫn 2 định dạng cũ (V2-01, nền tảng cho V2-02/V2-03), `SendMessage`/`GetConversation` đổi sang hỏi AI và lưu content bằng JSON mảng block thay chỉ báo marker text, xoá `extractGeneratedFile` (V2-02), FE (`HoiDapView.vue`) render bong bóng chat theo từng block — nhiều file kết quả trong 1 câu trả lời đều hiện chip riêng, xoá hack tách câu dẫn `stripChatPreamble` (V2-03, hoàn tất làn V2 giai đoạn 1), panel bên phải (V-05) co giãn width bằng kéo handle cạnh trái, 240-640px, chỉ giữ trong phiên làm việc (V-07), tiêu đề hội thoại tự sinh cắt theo rune thay byte + trim khoảng trắng, tránh vỡ ký tự UTF-8 đa-byte (H-01), tiêu đề khung chat hết hard-code, lấy đúng theo hội thoại đang mở từ `historyItems` (H-02), gộp "File trong phiên này" từ cột riêng `HoiDapView` sang sidebar chung `AppShell.vue`, chỉ hiện ở route `/hoi-dap` — `useSessionFiles` không phải singleton nên gọi thêm 1 instance riêng ở `AppShell` để hiển thị (G-01, lộ trình v2, làn `G`), ẩn hẳn khối "Lịch sử hội thoại" ở các màn khác Hỏi đáp bằng cùng điều kiện route (`v-if`, không phải CSS), thay thế hành vi "bấm lịch sử từ Cài đặt" của `R-15` (G-02).
- [[component-library]] — thư viện component `sora-*` (làn C): component đã xong, quyết định props/API, danh sách còn lại.
- [[man-hinh-hoi-dap-cai-dat]] — view Hỏi đáp (`HoiDapView.vue`) và Cài đặt (`CaiDatView.vue`), BE `model_connections` (làn M/S): đã xong, quyết định kỹ thuật, còn lại.
- [[moi-truong-thi-cong]] — nền tảng sản phẩm (Windows/macOS/Linux) vs. môi trường thi công cloud (chỉ Linux, không GUI thật) — ảnh hưởng tới tiêu chí "xong" của mọi hạng mục.

## UI/UX

- [[prototype-ui]] — 3 artboard Claude Artifacts (Components, Main "Hỏi đáp", Settings "Cài đặt"), state đã thiết kế.

- [[wails-v3-migration]] — bảng đối chiếu API Wails v2→v3 (khởi tạo app, service/bind, event, dialog, tray, CLI, `wails.json`), lý do migrate (package updater chính thức + v3 đã ổn định), điểm đã/chưa xác nhận, dùng cho làn `W` trong `docs/lo-trinh-v2.md`.

## Lộ trình & vận hành

- [[lo-trinh-va-lan]] — 8 làn (N/C/M/S/F/D/A/X) **lộ trình v1** (mốc M1–M4, đường găng, nguyên tắc chia việc, quy trình `/sora-new-feature`, trạng thái tiến độ hiện tại) **+ lộ trình v2** (`docs/lo-trinh-v2.md`, bổ sung, không sửa v1): làn `P` (Plugin — Connectors & Skills, chưa làm), `W` (nâng cấp Wails v3, ✅, xem [[wails-v3-migration]]), `U` (Update App, ✅), `V` (preview Markdown trong chat, ✅), `H` (fix tiêu đề hội thoại, ✅), `G` (fix lệch giao diện sau `R-15` — **✅ toàn bộ** `G-01`/`G-02`/`G-03`: gộp "File trong phiên này" vào sidebar chung `AppShell` + ẩn "Lịch sử hội thoại" ở màn khác Hỏi đáp + sửa `CaiDatView` không cuộn được trên màn hình thấp), `T` (tray & notification, 🚧 3/7: `T-01`/`T-02`/`T-03` xong — tray icon, ẩn khi đóng, khôi phục cửa sổ qua double-click icon), `K` (crawl URL trong Hỏi đáp, ✅), `V2` (content message có cấu trúc — `MessageBlock` JSON thay marker-in-text, ✅), `L` (log request/response LLM, ✅), `PG` (phân trang tin nhắn, **✅ toàn bộ** `PG-01`/`PG-02`: BE phân trang `GetConversation` + `HasMore`, FE loading state + tự động tải thêm khi cuộn lên đầu khung chat), `RM` (**✅ toàn bộ** `RM-01`: gỡ bỏ hoàn toàn tính năng Chỉ số nổi bật, panel bên phải chỉ còn xem file).

## Nguồn (raw)

- `raw/nghiep-vu.md`, `raw/cong-nghe.md`, `raw/lo-trinh.md`, `raw/lo-trinh-v2.md` — bản sao gốc từ `docs/` tại thời điểm ingest gần nhất (xem `log.md`).
