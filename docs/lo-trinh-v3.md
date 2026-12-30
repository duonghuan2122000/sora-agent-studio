# Lộ trình triển khai v3 — Memory (bộ nhớ dài hạn cho app)

Đi kèm [lộ trình v1](lo-trinh.md) và [lộ trình v2](lo-trinh-v2.md) (không sửa 2 file đó — các hạng mục dưới đây là lộ trình bổ sung cho tính năng Memory). Theo đúng nguyên tắc chia việc ở `lo-trinh.md` mục 1: mỗi hạng mục dưới 4 giờ, một PR nhỏ hoàn thiện cả thi công lẫn test.

## 1. Bối cảnh & research

**Vấn đề**: hiện tại mỗi hội thoại chỉ có lịch sử tin nhắn của chính nó (`internal/history`, cắt bớt theo `PG` — xem `lo-trinh-v2.md`). App không nhớ gì về người dùng/sở thích/ràng buộc giữa các hội thoại khác nhau — mỗi lần mở hội thoại mới là bắt đầu lại từ đầu.

**Các bên đang xử lý ra sao**:

- **ChatGPT Memory**: hai cơ chế song song — (a) người dùng tự yêu cầu "nhớ giúp tôi X" → lưu thẳng ngay; (b) sau mỗi phiên, model tự trích các fact đáng nhớ (sở thích, ràng buộc, thông tin cá nhân lặp lại) thành các dòng ngắn, lưu vào **một kho riêng tách khỏi transcript gốc**, có bước dedupe/cập nhật khi fact mới mâu thuẫn fact cũ. Người dùng xem/sửa/xoá được từng dòng trong Settings.
- **Mem0 / MemGPT (Letta)**: tách hai tầng — "core memory" (vài trăm token, luôn nhét thẳng vào system prompt mọi lượt chat) và "archival memory" (kho lớn hơn, chỉ truy xuất bằng vector search khi câu hỏi hiện tại cần) — tránh nhét toàn bộ lịch sử thô vào context.
- **Điểm chung giữa các bên**:
  1. Memory **không phải** lưu nguyên transcript — là bản **tóm tắt/fact đã chưng cất**, ngắn, có cấu trúc (mỗi fact một dòng/entry).
  2. Việc chưng cất chạy **nền, định kỳ hoặc theo ngưỡng** (sau N lượt chat, hoặc khi hội thoại idle một khoảng) — không chặn luồng chat chính, không tốn thêm 1 lượt gọi LLM mỗi câu hỏi.
  3. Luôn **cho người dùng xem và sửa/xoá tay** — model trích sai/thừa là chuyện thật, cần có đường thoát.
  4. Có bước **merge/dedupe** khi tổng hợp lần sau phát hiện fact mới trùng hoặc mâu thuẫn fact cũ, không cộng dồn vô hạn.

**Giải pháp chọn cho Sora Agent Studio** (tận dụng hạ tầng sẵn có — `internal/settings` cho cấu hình, `internal/history` cho việc đọc lịch sử hội thoại, `internal/llm.Chat` cho việc gọi model tóm tắt, pattern migration `.sql` đã có):

- Mức 1 (bắt buộc, lõi tính năng): bảng + CRUD memory, job tổng hợp theo ngưỡng số lượt tin nhắn (đơn giản, không cần scheduler/cron thật), nạp memory vào system prompt mỗi `SendMessage`, UI xem/sửa/xoá/bật-tắt trong Cài đặt.
- Ngoài phạm vi (không làm ở lộ trình này): vector search/embedding riêng cho memory (dự án đã có `internal/embedding` cho file, không tái dùng ở đây vì số lượng memory nhỏ, nạp hết vào system prompt là đủ — chỉ cân nhắc lại nếu memory phình to hàng trăm dòng); memory theo multi-user (app hiện là single-user local).

## 2. Làn mới: `MEM` — Memory (tổng hợp & ghi nhớ giữa các hội thoại)

| Làn | Phạm vi | Dựa theo |
| --- | --- | --- |
| `MEM` — Memory | Bảng + CRUD memory, job tổng hợp định kỳ từ lịch sử hội thoại, nạp memory vào system prompt, màn hình quản lý trong Cài đặt | Research ở mục 1 (ChatGPT Memory, Mem0/MemGPT) |

**Phụ thuộc vào lộ trình v1/v2**: `N-02` (hđ, hợp đồng DB/migration runner), `M-08` (gọi LLM cơ bản), `M-09` (system prompt), `S-01` (khung Cài đặt) phải `✅` trước khi bắt đầu làn `MEM`.

**Quy ước file riêng cho làn `MEM`** (tránh xung đột với làn khác):

| Chỗ | Cách tránh |
| --- | --- |
| `app/core/internal/memory/` | Package riêng cho CRUD + job tổng hợp, không sửa `internal/history`/`internal/llm` ngoài phần đọc API công khai đã có |
| `app/core/database/migrations/` | Chỉ thêm file migration mới (`memories`), không sửa migration làn khác |
| `app/ui/src/views/CaiDatView.vue` | Chỉ thêm 1 tab/section "Memory" mới, không sửa tab khác |
| `app/ui/src/components/sora-memory-*` | Component riêng cho danh sách/sửa memory |

## 3. Các hạng mục

| Mã | Hạng mục | Phạm vi | Giờ | Phụ thuộc | Tiêu chí xong |
| --- | --- | --- | --- | --- | --- |
| MEM-01 | Bảng `memories` (migration `.sql`: `id, content, source_conversation_id, created_at, updated_at`) + CRUD trong `internal/memory` (`List`, `Create`, `Update`, `Delete`) | BE | 2 | N-02 (hđ) | Unit test CRUD qua SQLite in-memory/tmp file; `Delete` xoá đúng 1 dòng, `List` trả theo thứ tự `updated_at` giảm dần |
| MEM-02 | Đếm số lượt tin nhắn mới của một hội thoại kể từ lần tổng hợp gần nhất (dùng `internal/history` đọc số message, lưu mốc đã tổng hợp qua `internal/settings` theo `conversation_id`); khi vượt ngưỡng cấu hình (mặc định 10 lượt) → đánh dấu hội thoại "cần tổng hợp" | BE | 2 | MEM-01, S-0x (hđ, nơi lưu ngưỡng nếu cho cấu hình — mặc định cứng nếu chưa có UI) | Unit test: hội thoại có đúng ngưỡng tin nhắn mới → trả `true` "cần tổng hợp"; dưới ngưỡng → `false`; sau khi tổng hợp xong mốc được cập nhật, không bị tính lại các tin nhắn cũ |
| MEM-03 | Job tổng hợp: khi một hội thoại "cần tổng hợp" (MEM-02), gọi `internal/llm.Chat` với prompt tóm tắt + trích fact đáng nhớ từ các tin nhắn mới, kèm danh sách memory hiện có để model tự merge/cập nhật (sửa memory cũ thay vì thêm trùng) hoặc thêm memory mới; ghi kết quả qua `internal/memory` (MEM-01); chạy bất đồng bộ ngay sau khi `SendMessage` trả lời xong (không chặn phản hồi cho người dùng) | BE | 3 | MEM-01, MEM-02, M-08 | Unit test với mock LLM: fact mới không trùng → `Create` thêm memory mới; fact mâu thuẫn memory cũ (vd đổi sở thích) → `Update` memory cũ thay vì tạo thêm dòng; lỗi gọi LLM không làm crash `SendMessage` (job chạy nền, log lỗi) |
| MEM-04 | Nạp toàn bộ memory đang có vào system prompt mỗi `SendMessage` (M-09) — ghép ngay sau phần system prompt gốc, trước lịch sử hội thoại; nếu không có memory nào thì không thêm đoạn nào (giữ nguyên prompt như hiện tại) | BE | 1 | MEM-01, M-09 | Unit test: có memory → `chatHistory` gửi lên LLM chứa đúng nội dung memory trong system message; không có memory → system message giữ nguyên như trước khi có `MEM-04` |
| MEM-05 | FE: thêm section "Memory" trong `CaiDatView.vue` — danh sách memory (nội dung + thời gian cập nhật), sửa nội dung tay, xoá từng dòng, công tắc bật/tắt toàn bộ tính năng memory (khi tắt: MEM-03 không chạy job mới, MEM-04 không nạp vào prompt) | FE | 3 | MEM-01, MEM-04, S-01 | Sửa 1 memory qua UI → lưu đúng DB thật, hiện lại đúng nội dung mới; xoá 1 memory → biến mất khỏi danh sách và không còn trong system prompt lượt chat kế tiếp; tắt công tắc → tạm dừng cả tổng hợp lẫn nạp prompt |

## 4. Bối cảnh & research — nén hội thoại dài (làn `CP`)

**Vấn đề**: `trimHistoryToTokenBudget` (`app/core/app.go`, hằng `defaultHistoryTokenBudget` = 4096 token) hiện cắt cứng — khi lịch sử hội thoại vượt ngân sách token, các tin nhắn cũ nhất bị **bỏ hẳn** (chỉ giữ tin nhắn cuối). Hội thoại dài → model "quên sạch" phần đầu.

**Các bên xử lý "nén" hội thoại dài ra sao**:

- **Sliding window** (cách hiện tại): đơn giản, rẻ, nhưng mất thông tin hoàn toàn.
- **Rolling summary** (LangChain `ConversationSummaryBufferMemory`, nhiều chatbot thương mại): khi vượt ngân sách, không xoá — gọi LLM tóm tắt đúng phần sắp bị cắt thành vài câu, giữ bản tóm tắt thay cho tin nhắn gốc; lần sau tóm tắt gộp (tóm tắt cũ + phần mới sắp cắt) nên không phình to vô hạn.
- **Hierarchical/recursive summary** (MemGPT, cơ chế `/compact` của chính Claude Code): tóm tắt theo tầng, giữ đuôi gần nhất nguyên văn, phần xa hơn càng nén chặt hơn.
- **Truy xuất theo ngữ nghĩa (RAG over history)**: nhúng từng đoạn hội thoại cũ, chỉ kéo lại đoạn liên quan tới câu hỏi hiện tại thay vì tóm tắt tuyến tính — dự án đã có hạ tầng này cho file (`internal/embedding`: `SaveChunks`, `FetchEmbeddings`, `GenerateAndSave`, `TopKChunks`), có thể tái dùng.

**Lưu ý**: tóm tắt hội thoại (nén) và `memory` (làn `MEM` ở mục 1-3) là hai việc khác nhau nhưng bổ trợ — `memory` giữ fact bền vững xuyên hội thoại, nén giữ mạch chuyện trong 1 hội thoại dài không bị cắt cụt.

**Giải pháp chọn**:

- Mức 1 (bắt buộc, thay cơ chế cắt cứng hiện tại): Rolling summary — khi sắp cắt tin nhắn cũ, gọi LLM tóm tắt gộp (tóm tắt cũ nếu có + phần sắp cắt) thành 1 đoạn ngắn, lưu lại theo hội thoại, chèn làm 1 system message trước phần lịch sử còn giữ nguyên văn.
- Mức 2 (tuỳ chọn, nâng cao hơn): khi câu hỏi hiện tại cần chi tiết cụ thể đã bị tóm gọn, nhúng từng đoạn hội thoại cũ (tái dùng `internal/embedding`), lấy lại top-k đoạn liên quan nhất bổ sung thêm vào context thay vì chỉ dựa vào bản tóm tắt chung.
- Ngoài phạm vi: không tóm tắt mọi lúc (tốn thêm 1 lượt gọi LLM mỗi câu hỏi) — chỉ kích hoạt khi thực sự vượt ngân sách, giống cơ chế cắt hiện tại.

## 5. Làn mới: `CP` — Compact (nén hội thoại dài)

| Làn | Phạm vi | Dựa theo |
| --- | --- | --- |
| `CP` — Compact | Thay cắt cứng lịch sử hội thoại bằng rolling summary qua LLM; tuỳ chọn truy xuất ngữ nghĩa đoạn cũ liên quan khi cần | Research ở mục 4 (LangChain summary buffer, MemGPT, `/compact` của Claude Code) |

**Phụ thuộc vào lộ trình v1/v2/v3**: `N-02` (hđ), `M-08`, `M-09` phải `✅`; `MEM-01` không bắt buộc nhưng nên xong trước để tránh 2 làn cùng sửa cách build `chatHistory` trong `SendMessage` nhiều lần.

**Quy ước file riêng cho làn `CP`**:

| Chỗ | Cách tránh |
| --- | --- |
| `app/core/internal/compact/` | Package riêng cho logic tóm tắt gộp + lưu/đọc bản tóm tắt, không sửa `internal/embedding` ngoài phần gọi API công khai đã có |
| `app/core/database/migrations/` | Chỉ thêm file migration mới (`conversation_summaries`), không sửa migration làn khác |
| `app/core/app.go` | Chỉ sửa đúng `trimHistoryToTokenBudget`/chỗ build `chatHistory` trong `SendMessage`, không đổi logic khác |

| Mã | Hạng mục | Phạm vi | Giờ | Phụ thuộc | Tiêu chí xong |
| --- | --- | --- | --- | --- | --- |
| CP-01 | Bảng `conversation_summaries` (migration `.sql`: `conversation_id` (unique), `summary`, `updated_at`) + CRUD `GetSummary`/`SaveSummary` trong `internal/compact` | BE | 1 | N-02 (hđ) | Unit test CRUD qua SQLite in-memory/tmp file; `SaveSummary` gọi lần 2 cho cùng `conversation_id` thì cập nhật (upsert), không tạo thêm dòng |
| CP-02 | Hàm tóm tắt gộp: nhận bản tóm tắt cũ (nếu có, từ `GetSummary`) + danh sách tin nhắn sắp bị cắt, gọi `internal/llm.Chat` với prompt tóm tắt (giữ ý chính, loại chi tiết thừa), trả về đoạn tóm tắt mới (giới hạn độ dài qua `llm.EstimateTokens`) | BE | 2 | CP-01, M-08 | Unit test với mock LLM: có tóm tắt cũ + tin nhắn mới sắp cắt → prompt gửi lên gồm cả hai; tóm tắt trả về không vượt ngưỡng độ dài cấu hình |
| CP-03 | Thay `trimHistoryToTokenBudget` trong `SendMessage`: khi lịch sử vượt ngân sách, trước khi cắt bỏ các tin nhắn cũ nhất → gọi CP-02 tóm tắt đúng phần sắp cắt, `SaveSummary` (CP-01), rồi chèn 1 system message "Tóm tắt phần đầu hội thoại: ..." ngay trước phần lịch sử còn giữ nguyên văn trong `chatHistory`; lỗi gọi LLM khi tóm tắt → rơi về hành vi cắt cứng cũ (không chặn `SendMessage`) | BE | 2 | CP-02 | Hội thoại dài vượt ngân sách → `chatHistory` gửi lên LLM chứa system message tóm tắt + các tin nhắn gần nhất nguyên văn, không còn tin nhắn cũ bị mất hẳn không dấu vết; lỗi tóm tắt (mock LLM lỗi) → vẫn cắt cứng như hành vi cũ, `SendMessage` không lỗi |
| CP-04 | (Mức 2, tuỳ chọn) Khi có bản tóm tắt (CP-01) và câu hỏi hiện tại cần chi tiết: nhúng từng tin nhắn đã bị tóm gọn (lưu lại nguyên văn trong bảng mới hoặc tái dùng `history`), dùng `internal/embedding.TopKChunks`-style truy xuất lấy top-k đoạn liên quan nhất theo câu hỏi hiện tại, bổ sung vào `chatHistory` cùng system message tóm tắt | BE | 3 | CP-03, N-0x (hđ, nơi có embedding model cấu hình — tái dùng cấu hình model embedding của làn A/file) | Unit test: câu hỏi khớp ngữ nghĩa với 1 đoạn cũ đã bị tóm gọn → đoạn đó được kéo lại nguyên văn vào `chatHistory`; câu hỏi không liên quan → không kéo thêm gì ngoài bản tóm tắt |

## 6. Bối cảnh & research — an ninh ứng dụng (làn `SEC`)

**Vấn đề**: rà soát toàn bộ `app/core` + `app/ui` (đọc code thật, không suy đoán) phát hiện một số điểm an ninh cần sửa, dù phần lõi (mã hoá API key AES-256-GCM, chặn SQL injection bằng placeholder, chặn SSRF qua `safeDialContext` kể cả theo redirect-chain, sanitize XSS bằng DOMPurify trước `v-html`, verify chữ ký update bằng Ed25519) đã làm đúng.

**Cách các bên khác xử lý tương tự** (app desktop lai webview: Electron/Tauri/Wails): nguyên tắc chung là **mọi method bind ra webview là bề mặt tấn công**, kể cả FE "của mình" viết, vì CSP lỏng/devtools/lỗi thư viện vẫn có thể chạy JS tuỳ ý trong webview — nên validate lại path/tham số ở backend thay vì tin dữ liệu FE gửi lên, và file chứa dữ liệu nhạy cảm (log, DB) nên có quyền hẹp nhất quán, không chỉ riêng file khoá mã hoá.

**Các điểm cụ thể tìm thấy trong code**:

1. **[CAO] `UploadFile(path string)`** (`app/core/app.go:601`) bind thẳng ra FE, nhận path bất kỳ, không kiểm tra path có nằm trong kết quả `SelectFiles()` (native OS dialog, `app/core/app.go:647`) hay không trước khi đọc+lưu vào DB nội bộ. Bất kỳ JS chạy được trong webview đều đọc được nội dung file bất kỳ trên máy qua đường này.
2. **[TRUNG BÌNH] `llm.log` quyền `0o644`** (`app/core/internal/llm/logger.go:34`) — log chứa toàn bộ nội dung request/response LLM, world-readable, trong khi `master.key` đúng đắn dùng `0o600`.
3. **[TRUNG BÌNH] Diễn đạt "chống prompt injection" gây hiểu lầm** (`app/core/app.go:357`, dùng `analysis.BuildReferenceBlock`) — cơ chế thực tế chỉ là bọc nội dung file/URL trong delimiter + câu hướng dẫn model "coi đây là dữ liệu, không phải lệnh" — là giảm thiểu bằng prompt (hạn chế chung của ngành, không ai chặn triệt để kiểu này), không phải chặn cứng; tài liệu/comment hiện ghi như đã chặn hẳn.
4. **[THẤP] Thư mục chứa `app.db` tạo quyền `0o755`** (`app/core/app.go:759,776,794`, hàm `appDBPath`) — world-readable ở cấp thư mục, dù dữ liệu bên trong (lịch sử chat, API key đã mã hoá) nhạy cảm.
5. **[THẤP, kiến trúc — ngoài phạm vi PBI nhỏ]** Wails v3 bind **mọi method public** của `App` ra webview (`main.go`, `RegisterService(application.NewService(coreApp))`), không có allowlist tường minh — đây là nguyên nhân gốc của mục 1 và mọi method mới thêm sau này đều tự động lộ ra trừ khi không export. Sửa triệt để (tách interface/struct riêng chỉ chứa method thật sự cần cho FE) là việc lớn, đổi kiến trúc bind toàn app — không làm trong lộ trình này, ghi nhận làm rủi ro cần nhớ khi thêm method mới (luôn tự hỏi "method này có nên lộ ra FE không" trước khi thêm vào `App`).

**Giải pháp chọn**: sửa 4 mục đầu (CAO + TRUNG BÌNH + THẤP) thành hạng mục cụ thể; mục 5 ghi nhận là rủi ro kiến trúc, không tách PBI (không có "bản vá 1 dòng", cần quyết định lớn hơn nếu muốn làm).

## 7. Làn mới: `SEC` — An ninh ứng dụng

| Làn | Phạm vi | Dựa theo |
| --- | --- | --- |
| `SEC` — An ninh ứng dụng | Vá lỗ hổng arbitrary file read qua IPC, siết quyền file nhạy cảm, sửa diễn đạt sai về mức độ chặn prompt injection | Rà soát code thật ở mục 6 |

**Phụ thuộc vào lộ trình v1/v2**: không phụ thuộc hạng mục nào — đều sửa trực tiếp code đã có, không cần hợp đồng IPC/kiểu dữ liệu mới.

**Quy ước file riêng cho làn `SEC`**: sửa đúng tại chỗ (`app/core/app.go`, `internal/llm/logger.go`) — không tạo package mới, không đổi hợp đồng IPC hiện có (trừ hành vi lỗi của `UploadFile` khi path không hợp lệ).

| Mã | Hạng mục | Phạm vi | Giờ | Phụ thuộc | Tiêu chí xong |
| --- | --- | --- | --- | --- | --- |
| SEC-01 | Vá `UploadFile`: `SelectFiles()` lưu lại danh sách path vừa trả về (whitelist dùng 1 lần, có TTL ngắn, lưu trong `App` struct); `UploadFile` chỉ chấp nhận path có trong whitelist đó, trả lỗi rõ ràng ("file chưa được chọn qua hộp thoại") nếu không khớp, và xoá khỏi whitelist sau khi dùng | BE | 2 | — | Unit test: `UploadFile` với path chưa qua `SelectFiles` → lỗi, không đọc file; path đúng vừa trả về từ `SelectFiles` (mock) → đọc/lưu thành công như cũ; gọi `UploadFile` 2 lần cùng 1 path đã dùng → lần 2 lỗi (whitelist dùng 1 lần) |
| SEC-02 | Đổi quyền tạo file `llm.log` từ `0o644` → `0o600` trong `internal/llm/logger.go` | BE | 1 | — | Unit test: tạo log mới → file có quyền `0600`; file log cũ đã tồn tại với quyền khác không bị crash khi ghi tiếp (chỉ áp dụng quyền mới cho file tạo mới) |
| SEC-03 | Đổi quyền thư mục config (`appDBPath` và nơi tạo thư mục tương tự trong `app.go`) từ `0o755` → `0o700` | BE | 1 | — | Unit test: thư mục được tạo mới có quyền `0700`; không phá vỡ test hiện có đọc/ghi `app.db` trong thư mục đó |
| SEC-04 | Sửa comment/tài liệu (`app.go:357` và chỗ liên quan trong `wiki/pages/kien-truc-ky-thuat.md`) từ "chống prompt injection" → đúng bản chất "giảm thiểu prompt injection bằng delimiter + hướng dẫn model coi là dữ liệu, không chặn tuyệt đối"; không đổi hành vi code | N (tài liệu) | 1 | — | Review: không còn chỗ nào trong code/wiki ghi "chặn hẳn" prompt injection; nội dung mới mô tả đúng giới hạn thật |

## 8. Checklist tiến độ thi công

### Làn MEM — Memory

- [ ] MEM-01 — Bảng `memories` + CRUD
- [ ] MEM-02 — Đếm ngưỡng lượt tin nhắn cần tổng hợp
- [ ] MEM-03 — Job tổng hợp (trích + merge fact mới qua LLM, chạy nền)
- [ ] MEM-04 — Nạp memory vào system prompt
- [ ] MEM-05 — FE màn hình quản lý memory trong Cài đặt

### Làn CP — Compact (nén hội thoại dài)

- [ ] CP-01 — Bảng `conversation_summaries` + CRUD
- [ ] CP-02 — Hàm tóm tắt gộp qua LLM
- [ ] CP-03 — Thay cắt cứng bằng rolling summary trong `SendMessage`
- [ ] CP-04 — (Mức 2) Truy xuất ngữ nghĩa đoạn cũ liên quan khi cần

### Làn SEC — An ninh ứng dụng

- [ ] SEC-01 — Vá `UploadFile` arbitrary file read (whitelist từ `SelectFiles`)
- [ ] SEC-02 — Siết quyền file `llm.log` về `0600`
- [ ] SEC-03 — Siết quyền thư mục config về `0700`
- [ ] SEC-04 — Sửa diễn đạt sai về mức độ chặn prompt injection
