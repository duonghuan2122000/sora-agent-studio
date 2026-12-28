# Lộ trình triển khai — Sora Agent Studio

Đi kèm [nghiệp vụ](nghiep-vu.md) và [công nghệ](cong-nghe.md). Prototype UI tham khảo ở [`prototype/`](../prototype/README.md) (artifact: https://claude.ai/artifact/PG89A5EsTbRb3mcDKjLdyK).

Tài liệu này chia công việc của app thành các **hạng mục dưới 4 giờ**, mỗi hạng mục thi công **và** test xong một phần tính năng/nghiệp vụ nhỏ, để nhiều người (hoặc nhiều phiên Claude) làm song song mà ít giẫm chân nhau.

## 1. Nguyên tắc chia việc

> **Ghi chú cơ chế Wails (2026-12-28)**: "IPC" trong file này chỉ là cách gọi tắt cho **method binding gốc của Wails v2** (bind trực tiếp trên struct `App` ở `app/core/app.go`) — project không tự viết lớp IPC/RPC nào. Trang `wails.io/features/bindings/methods/` hiện thuộc tài liệu **Wails v3** (khái niệm "Services", còn alpha) — project **giữ nguyên Wails v2**, không nâng cấp v3 vì đổi hẳn mô hình (tách Service struct riêng, cần CLI `wails3 generate bindings` không có trong môi trường cloud này). Chi tiết xem `cong-nghe.md` mục 2.

- **Chỉ thi công/test được bằng dòng lệnh trên Linux** (xem `cong-nghe.md` mục 0): mọi "Tiêu chí xong" trong file này chỉ yêu cầu build/test tự động qua được, không yêu cầu mở app bằng mắt trên GUI thật hay build thử Windows/macOS — những việc đó cần máy thật, ngoài phạm vi các phiên Claude Code chạy trong cloud.
- **Dưới 4 giờ**: ước lượng ở cột "Giờ" đã gồm viết test và tự kiểm tra; phần dư dành cho review/sửa. Thấy sẽ vượt 4 giờ khi đang làm → dừng lại, tách thành `X-nna`, `X-nnb`… và cập nhật file này.
- **Một hạng mục = một PR nhỏ, hoàn thiện cả thi công lẫn test** cho đúng phần việc ghi ở cột "Phạm vi"/"Tiêu chí xong" — không để lại phần dang dở cho hạng mục sau gánh.
- **Hợp đồng đi trước**: hạng mục nào định nghĩa kiểu dữ liệu/IPC method mới đều cập nhật `app/core/pkg/types/types.go` + `app/ui/src/shared/types.ts` (và `events.go`/`events.ts` nếu có event mới) ngay trong PR đó, theo quy ước ở `cong-nghe.md` mục 2 và 6.
- **UI trước, nối dữ liệu thật sau**: các hạng mục làn `C` và phần khung của làn `M`/`S` làm theo đúng prototype (`prototype/*.dc.html`) với dữ liệu mock trước; các hạng mục BE (`F`, `D`, `A`, và các mục "nối BE thật" trong `M`/`S`) thay mock bằng dữ liệu thật sau, không sửa lại UI đã chốt trừ khi hợp đồng đổi.
- **Mỗi làn sở hữu file/thư mục riêng** để giảm xung đột (xem bảng ở mục 2).
- **Chỉ bắt đầu khi phụ thuộc đã merge** (`✅`), trừ phụ thuộc ghi `(hđ)` — chỉ cần hợp đồng kiểu dữ liệu đã chốt (`🚧` cũng đủ).
- **Đánh dấu trạng thái ngay trong ô Mã**: `🚧 N-01` khi bắt đầu làm, `✅ N-01` khi đã merge và mọi kiểm tra đều qua. Lệnh `/sora-new-feature` đọc các dấu này để tự chọn hạng mục kế tiếp (hạng mục đầu tiên chưa đánh dấu có mọi phụ thuộc đã `✅`, hoặc `🚧` nếu phụ thuộc đó ghi `(hđ)`).
- **Dữ liệu nhạy cảm không mặc định lưu plaintext**: API key/secret của kết nối model (`model_connections`) và nói chung bất kỳ cột nào chứa credential phải mã hoá tại rest (xem `S-08`); toàn bộ file SQLite cục bộ (lịch sử chat, nội dung file người dùng đã nạp/convert) cần đánh giá mã hoá tại rest ở mức file/DB (xem `X-04`) trước khi coi app là sẵn sàng phát hành — một hạng mục nền (`N-02`, `S-02`...) ghi TODO mã hoá là tạm chấp nhận được trong giai đoạn khung, nhưng phải có hạng mục theo sau xử lý TODO đó trước mốc hoàn thiện (`X`).

### Điểm hay xung đột khi làm song song

| Chỗ | Cách tránh |
| --- | --- |
| `app/core/pkg/events/events.go`, `app/ui/src/shared/events.ts` | Mỗi hạng mục chỉ thêm hằng số event mới của mình, không sửa dòng người khác đã thêm |
| `app/core/pkg/types/types.go`, `app/ui/src/shared/types.ts` | Mỗi hạng mục thêm struct/type riêng ở cuối file, không gộp sửa struct đã có trừ khi hợp đồng đổi thật |
| `app/core/database/migrations/` | Tên file có tiền tố thời gian; chỉ thêm file mới, không sửa migration đã merge |
| `app/ui/src/components/` | Mỗi hạng mục làn `C` một thư mục component riêng (`sora-button/`, `sora-input/`…) |
| `app/ui/src/views/` | Làn `M` sở hữu view Hỏi đáp, làn `S` sở hữu view Cài đặt — không sửa view của làn khác |
| `app/core/internal/` | Mỗi làn BE (`F` đọc file, `D` convert, `A` phân tích) một package con riêng (`internal/parser/`, `internal/converter/`, `internal/analysis/`) |

### Định nghĩa "xong" (áp dụng mọi hạng mục)

- Đúng nghiệp vụ liên quan trong `nghiep-vu.md` và quy ước công nghệ trong `cong-nghe.md` (IPC, event, SCSS/BEM, type safety).
- Có test: Go (`go test ./...`) cho logic ở `internal/`; Vue/TS (`vitest run`) cho component/composable liên quan tới hạng mục.
- Qua `golangci-lint run` (nếu đụng Go), `eslint .` + `vue-tsc --noEmit` + `vitest run` (nếu đụng FE).
- UI mới dựng đúng theo artboard tương ứng trong `prototype/` (so khớp bằng mắt, không cần pixel-perfect).
- Không hard-code chuỗi event, không định nghĩa lặp type/const đã có trong file dùng chung.

## 2. Tổng quan theo làn

| Làn | Phạm vi | Dựa theo |
| --- | --- | --- |
| `N` — Nền tảng | Scaffold Wails, DB, hợp đồng IPC khung, lint/test tooling, khung layout app | `cong-nghe.md` |
| `C` — Component Library | Toàn bộ UI control `sora-*` dùng chung | `prototype/Components.dc.html` |
| `M` — Hỏi đáp | Màn chat chính: hội thoại, context usage, bước xử lý AI, chỉ số nổi bật, state lỗi/kéo-thả, lưu lịch sử, gọi LLM cơ bản | `prototype/Main.dc.html`, `nghiep-vu.md` 3.1 |
| `S` — Cài đặt | Kết nối Model/Provider (CRUD, test kết nối, load model), Prompt & Instruction | `prototype/Settings.dc.html` |
| `F` — Đọc file | Parser PDF/Word/Excel, IPC nạp file | `nghiep-vu.md` 3.2 |
| `D` — Chuyển đổi `.md` | Converter từng định dạng sang Markdown, cache, export | `nghiep-vu.md` 3.3 |
| `A` — Phân tích | Đẩy thẳng context / RAG (chunk, embedding, retrieval), chỉ số nổi bật tự động | `nghiep-vu.md` 3.4 |
| `X` — Hoàn thiện | Nối các state thật (lỗi, context usage), đóng gói/build | Toàn bộ |
| `R` — Phản hồi vòng 2 | Nối nốt phần sidebar/header Hỏi đáp còn mock (lịch sử hội thoại, chọn kết nối/model), loading cho chat tự do, streaming câu trả lời, rà soát UI so prototype | Phản hồi người dùng sau khi `N`...`X` đã ✅ 100% |

```mermaid
flowchart LR
    N[Đợt 0<br/>Nền tảng] --> C[Làn C<br/>Component Library]
    C --> M1[M-01..M-03<br/>Khung Hỏi đáp]
    C --> S1[S-01<br/>Khung Cài đặt]
    M1 --> M2[M-07, M-08<br/>Lưu lịch sử + gọi LLM]
    S1 --> S2[S-02..S-07<br/>CRUD kết nối + prompt]
    S2 --> M2
    M2 --> F[Làn F<br/>Đọc file]
    F --> D[Làn D<br/>Convert .md]
    D --> A[Làn A<br/>Phân tích/RAG]
    A --> X[Làn X<br/>Hoàn thiện]
    M2 --> X
```

| Mốc | Hạng mục cần xong | Demo được |
| --- | --- | --- |
| **M1 — Khung UI tĩnh** | N-01…N-07, C-01…C-08, M-01…M-06, S-01 | Mở app, thấy đủ 3 màn hình đúng prototype, chuyển trạng thái UI (steps, chỉ số nổi bật, lỗi, kéo-thả) bằng dữ liệu mock |
| **M2 — Hỏi đáp cơ bản chạy thật** | S-02…S-07, M-07, M-08 | Thêm kết nối model thật, hỏi đáp tự do, lịch sử lưu lại khi mở lại app |
| **M3 — Đọc & chuyển đổi file** | F-01…F-06, D-01…D-05 | Nạp file PDF/Word/Excel, xem nội dung `.md` đã convert ngay trong chat |
| **M4 — Phân tích hoàn chỉnh (MVP)** | A-01…A-06, X-01…X-03 | Hỏi đáp dựa trên file lớn (RAG), chỉ số nổi bật tự động, context usage và state lỗi đều là dữ liệu thật |

**Đường găng** (ưu tiên làm theo thứ tự này nếu chỉ có một người/một phiên): N-01 → N-02 → N-03/N-04 → N-05 → N-07 → C-01 → C-05 → C-06 → M-01 → S-01 → S-02 → S-03 → M-07 → M-08 → F-01 → D-01 → D-04 → A-01 → A-05. Các hạng mục ngoài chuỗi này làm song song được.

## 3. Đợt 0 — Nền tảng

| Mã | Hạng mục | Phạm vi | Giờ | Phụ thuộc | Tiêu chí xong |
| --- | --- | --- | --- | --- | --- |
| ✅ N-01 | Khởi tạo dự án Wails: `wails init` (template vue-ts) | BE+FE | 2 | — | `app/core` (Go module) + `app/ui` (Vue+Vite+TS) tồn tại đúng cấu trúc ở `cong-nghe.md` mục 2; `wails build` (Linux) qua không lỗi; `xvfb-run wails dev` khởi động được và thoát sạch (không crash), log không có lỗi — xem giới hạn môi trường ở `cong-nghe.md` mục 0 |
| ✅ N-02 | Thiết lập SQLite + migration runner (đọc file `.sql` versioned, áp dụng tuần tự) + migration đầu tiên (bảng rỗng `schema_migrations`) | BE | 3 | N-01 | `app/core/database/migrations/0001_init.sql` chạy được khi start app; có unit test cho migration runner |
| ✅ N-03 | File hợp đồng event khung: `app/core/pkg/events/events.go` + `app/ui/src/shared/events.ts` (rỗng, chỉ có 1 hằng số ví dụ + convention comment) | BE+FE | 1 | N-01 | Hai file tồn tại, Go build + `vue-tsc --noEmit` qua; README ngắn trong file giải thích quy ước thêm hằng số mới |
| ✅ N-04 | File hợp đồng type khung: `app/core/pkg/types/types.go` + `app/ui/src/shared/types.ts` (rỗng, 1 struct ví dụ) | BE+FE | 1 | N-01 | Tương tự N-03, cho type/const/enum dùng chung |
| ✅ N-05 | SCSS nền: `_variables.scss` (màu/spacing/font theo palette prototype), `_mixins.scss`, reset tối thiểu, import vào `main.scss` | FE | 2 | N-01 | Biến SCSS khớp màu/spacing dùng trong `prototype/*.dc.html` (`--bg`, `--surface`, `--accent`...); build Vite qua |
| ✅ N-06 | Thiết lập lint/test tooling: `golangci-lint` config (Go), ESLint+Prettier+`vue-tsc` (FE), Vitest config, script `make check`/npm script gộp | BE+FE | 3 | N-01 | 4 lệnh ở `cong-nghe.md` mục 7 "Kiểm tra bắt buộc" chạy được (pass trên code rỗng hiện tại) |
| ✅ N-07 | Khung layout app (`AppShell.vue`): sidebar tĩnh (logo, nav Hỏi đáp/Cài đặt — chưa gạch chân, theo sửa ở prototype) + router 2 route, chưa có nội dung bên trong view | FE | 3 | N-01, N-05 | Router chuyển giữa 2 view trống; sidebar khớp bố cục `prototype/Main.dc.html` phần `<aside>` ngoài cùng; `vitest run` có ít nhất 1 test render |
## 4. Làn C — Component Library (`sora-*`)

Mỗi hạng mục: dựng đúng 1 nhóm component trong `prototype/Components.dc.html`, viết `.vue` + `.scss` riêng theo BEM, có Storybook-less demo (dùng ngay trong view) hoặc unit test props/emit.

| Mã | Hạng mục | Phạm vi | Giờ | Phụ thuộc | Tiêu chí xong |
| --- | --- | --- | --- | --- | --- |
| ✅ C-01 | `sora-button` (primary/secondary/ghost/danger/disabled/icon-only) | FE | 2 | N-05, N-06 | Props `variant`, `disabled`, slot icon; test Vitest cho từng variant render đúng class; khớp hình `Components.dc.html` phần `sora-button` |
| ✅ C-02 | `sora-input` + `sora-textarea` + `sora-select` (kèm state lỗi) | FE | 3 | N-05, N-06 | Props `label`, `error`, `modelValue` (v-model); test render + emit `update:modelValue`; khớp phần `sora-input / sora-textarea / sora-select` |
| ✅ C-03 | `sora-tag` (default/thành công/cảnh báo/lỗi/trung tính) | FE | 1 | N-05, N-06 | Props `tone`; test render đúng class theo tone |
| ✅ C-04 | `sora-file-chip` + `sora-dropzone` (chỉ UI: hiển thị file, sự kiện `@drop`/`@files-selected`, chưa xử lý nghiệp vụ) | FE | 3 | N-05, N-06 | Test giả lập event `drop`/`change` phát đúng payload; khớp phần `sora-file-chip / sora-dropzone` |
| ✅ C-05 | `sora-tabs` + `sora-nav-item` | FE | 2 | N-05, N-06 | Props `items`, `activeKey`, emit `update:activeKey`; test chuyển tab đổi `activeKey`; khớp phần `sora-tabs / sora-nav-item` |
| ✅ C-06 | `sora-chat-bubble` (role user/assistant) | FE | 1 | N-05, N-06 | Props `role`, slot nội dung; test render đúng class theo role |
| ✅ C-07 | `sora-progress` + `sora-spinner` + `sora-avatar` | FE | 2 | N-05, N-06 | Props tương ứng (`percent`, `label`, `initials`/`src`); test render; `sora-spinner` dùng được cho khối "đang xử lý" ở làn M |
| ✅ C-08 | `sora-modal` (header/body/footer slot, nút đóng, backdrop) | FE | 2 | N-05, N-06 | Props `open`, emit `close`; test mở/đóng qua prop; khớp phần `sora-modal` (ví dụ "Xoá hội thoại này?") |

## 5. Làn M — Hỏi đáp (màn chính)

Dựng UI trước bằng dữ liệu mock đúng `prototype/Main.dc.html`, sau đó nối dần dữ liệu/IPC thật. Không gộp tab "Nội dung .md"/"File gốc" riêng — mọi nội dung hiện ngay trong luồng chat theo đúng thiết kế đã chốt.

| Mã | Hạng mục | Phạm vi | Giờ | Phụ thuộc | Tiêu chí xong |
| --- | --- | --- | --- | --- | --- |
| ✅ M-01 | Khung view Hỏi đáp tĩnh: sidebar (nút phiên mới, nav, "File trong phiên này", lịch sử hội thoại mock, user), header (tiêu đề, model `<select>` mock), khung chat + input bar | FE | 3 | N-07, C-01, C-02, C-05, C-06 | Layout khớp `Main.dc.html` (trừ phần context usage/chỉ số nổi bật/steps — làm ở M-02…M-04); dữ liệu mock cứng trong component |
| ✅ M-02 | Context-usage indicator (icon + progress bar nhỏ + "x/y token") trong header, nhận props từ ngoài (chưa nối BE thật) | FE | 1 | M-01, C-07 | Component riêng `ContextUsageBadge.vue` nhận `used`/`total`; test tính % hiển thị đúng |
| ✅ M-03 | Khối "các bước AI đang xử lý" — component mở/thu gọn, nhận danh sách bước kèm trạng thái `done/doing/pending` | FE | 2 | M-01, C-07 | Component `ProcessingSteps.vue`; test render 3 trạng thái icon đúng (check xanh / spinner xoay / vòng tròn chấm); khớp 2 biến thể trong prototype (đã xong & đang chạy dở) |
| ✅ M-04 | Panel "Chỉ số nổi bật" ẩn/hiện qua nút toggle ở header + link trong câu trả lời | FE | 2 | M-01, C-07 | State ẩn/hiện bằng Pinia/composable cục bộ của view; mặc định ẩn; test toggle đổi trạng thái hiển thị |
| ✅ M-05 | 2 state lỗi (lỗi mạng, lỗi không xác định) — component `ChatErrorCard.vue` với props `kind`, nút "Thử lại" phát emit | FE | 2 | M-01, C-01 | Test emit `retry` khi bấm nút; khớp 2 card lỗi trong prototype |
| ✅ M-06 | Overlay kéo-thả file phủ khung chat: lắng nghe `dragenter/dragover/dragleave/drop` thật trên vùng chat (chưa xử lý file, chỉ emit danh sách `File[]`) | FE | 3 | M-01, C-04 | Kéo file thật vào vùng chat (test bằng cách giả lập DragEvent) hiện overlay đúng thiết kế, thả ra phát event với danh sách file |
| ✅ M-07 | Lưu & tải lịch sử hội thoại: migration bảng `conversations`, `messages`; IPC `ListConversations`, `GetConversation`, `SaveMessage` | BE | 3 | N-02, N-03, N-04 | Unit test Go cho repository (tạo, liệt kê, lấy theo id, thêm message); cập nhật `types.go`/`events.go` nếu cần |
| ✅ M-08 | Nối Hỏi đáp tự do với LLM thật: IPC `SendMessage` (dùng kết nối mặc định từ làn S), lưu câu hỏi/trả lời qua M-07, FE thay mock bằng gọi IPC thật + event streaming nếu có | BE+FE | 3 | M-01, M-07, S-02 | Gõ câu hỏi không kèm file → nhận trả lời thật từ model đã cấu hình; lưu vào DB; test Go cho use-case gửi/nhận, test FE cho composable gọi IPC (mock IPC layer) |
| ✅ M-09 | `SendMessage` (M-08) đọc `system_prompt` đã lưu (S-06) và chèn thành message `role: "system"` đầu tiên trong `chatHistory` gửi lên LLM (hiện đang thiếu hoàn toàn) — nếu `system_prompt` rỗng thì không chèn message system | BE | 1 | M-08, S-06 | Unit test: `SendMessage` với `system_prompt` đã lưu khác rỗng → message đầu tiên gửi tới `llm.Chat` có `Role == "system"` đúng nội dung; `system_prompt` rỗng → không có message system nào trong request |
| ✅ M-10 | `SendMessage` (M-08) giới hạn lịch sử hội thoại gửi lên LLM theo ngân sách token thay vì gửi nguyên toàn bộ `detail.Messages`: hàm ước lượng token đơn giản (độ dài ký tự / hệ số, chưa cần tokenizer chính xác — việc đó thuộc `X-01`), cắt bớt các message cũ nhất khi tổng vượt ngưỡng cấu hình được (hằng số hoặc `app_settings`), luôn giữ message system (M-09) và câu hỏi mới nhất | BE | 2 | M-08 | Unit test: hội thoại có lịch sử vượt ngưỡng token giả lập → message gửi tới `llm.Chat` chỉ còn các message gần nhất (message cũ nhất bị cắt trước), message system và câu hỏi hiện tại luôn còn trong danh sách gửi đi |

## 6. Làn S — Cài đặt

| Mã | Hạng mục | Phạm vi | Giờ | Phụ thuộc | Tiêu chí xong |
| --- | --- | --- | --- | --- | --- |
| ✅ S-01 | Khung view Cài đặt tĩnh: tab "Model & Provider" / "Prompt & Instruction", danh sách kết nối + form thêm kết nối (mock), 2 textarea prompt (mock) | FE | 3 | N-07, C-01, C-02, C-05 | Layout khớp `Settings.dc.html`; chuyển tab bằng `sora-tabs` (C-05) |
| ✅ S-02 | BE: migration bảng `model_connections` (tên, base_url, api_key mã hoá/plaintext tuỳ quyết định bảo mật, model_id mặc định, header xác thực, is_default) + IPC `ListConnections`, `SaveConnection`, `DeleteConnection`, `SetDefaultConnection` | BE | 3 | N-02, N-03, N-04 | Unit test CRUD + test "chỉ 1 kết nối là mặc định tại một thời điểm" |
| ✅ S-03 | FE: nối danh sách + form "Thêm kết nối mới" của S-01 với IPC thật của S-02, bỏ mock | FE | 3 | S-01, S-02 | Thêm/sửa/xoá/đặt mặc định một kết nối qua UI, phản ánh đúng dữ liệu SQLite (test thủ công + test FE composable) |
| ✅ S-04 | Nút "Kiểm tra kết nối": IPC `TestConnection(id hoặc form data)` — gọi thử 1 request nhẹ tới Base URL, trả `ok` hoặc lỗi kèm thông điệp | BE+FE | 2 | S-02 | Unit test Go với HTTP server giả lập (thành công/lỗi/timeout); FE hiển thị kết quả ngay dưới nút |
| ✅ S-05 | Nút "Tải danh sách model": IPC `ListRemoteModels(connectionDraft)` gọi `GET {base_url}/models` chuẩn OpenAI-compatible, map kết quả vào bảng model khả dụng (FE đã có ở S-01) | BE+FE | 3 | S-04 | Unit test Go parse response mẫu (OpenAI, và 1 response tối giản kiểu Ollama); FE đổ danh sách vào bảng editable, cho sửa tên hiển thị trước khi lưu |
| ✅ S-06 | BE: migration bảng `app_settings` (key/value) + IPC `GetSetting`, `SaveSetting` dùng chung cho `system_prompt` và `user_prompt_default` | BE | 2 | N-02, N-03, N-04 | Unit test get/save/overwrite; giá trị mặc định có sẵn khi DB rỗng (system prompt gốc) |
| ✅ S-07 | FE: nối tab "Prompt & Instruction" (system prompt, user prompt mặc định, nút "Khôi phục mặc định", "Lưu thay đổi") với S-06 | FE | 2 | S-01, S-06 | Sửa và lưu thật, mở lại app vẫn giữ giá trị; nút khôi phục mặc định trả lại system prompt gốc |
| ✅ S-08 | Mã hoá `api_key` tại rest trong `model_connections` (đang lưu plaintext từ S-02): mã hoá đối xứng (AES-256-GCM) trước khi ghi DB, giải mã khi đọc ra phục vụ gọi API/test kết nối; khoá mã hoá (master key) sinh ngẫu nhiên, lưu file riêng trong thư mục user data (quyền file hạn chế, không commit/log ra ngoài), tách biệt khỏi file DB | BE | 3 | S-02 | Migration/script một lần mã hoá lại các `api_key` plaintext đã có (nếu DB không rỗng); unit test round-trip mã hoá/giải mã; test đọc trực tiếp cột `api_key` trong SQLite xác nhận không còn là chuỗi plaintext gốc; `TestConnection`/`ListRemoteModels` (S-04/S-05) vẫn hoạt động đúng sau khi đổi |

## 7. Làn F — Đọc file (parser)

| Mã | Hạng mục | Phạm vi | Giờ | Phụ thuộc | Tiêu chí xong |
| --- | --- | --- | --- | --- | --- |
| ✅ F-01 | Parser Excel (`.xlsx`/`.csv`): đọc theo sheet, giữ cấu trúc hàng/cột, trả về struct trung gian (`[]Sheet{Name, Rows [][]string}`) | BE | 3 | N-04 | `internal/parser/excel.go`; unit test với file mẫu nhỏ (nhiều sheet, ô trống, số/ngày) |
| ✅ F-02 | Parser Word (`.docx`): trích heading, đoạn văn, bảng, danh sách → struct trung gian tương tự (`[]Block{Type, Text, TableRows...}`) | BE | 3 | N-04 | `internal/parser/docx.go`; unit test với file mẫu (heading nhiều cấp, bảng, list) |
| ✅ F-03 | Parser PDF (có text layer): trích text theo trang → `[]Page{Number, Text}` | BE | 3 | N-04 | `internal/parser/pdf.go`; unit test với PDF mẫu nhiều trang; ghi rõ giới hạn (chưa xử lý PDF scan) |
| ✅ F-04 | Spike OCR cho PDF scan: đánh giá 1 thư viện/engine OCR local, thử trích text từ 1 PDF ảnh mẫu | BE | 3 | F-03 | Giới hạn 3 giờ, dừng đúng giờ dù chưa xong; ghi kết luận (khả thi hay không, chi phí, độ chính xác) vào `nghiep-vu.md` mục "Rủi ro cần lưu ý" (3.2) |
| ✅ F-05 | IPC `UploadFile(path)`: nhận đường dẫn file, lưu metadata vào bảng `files` (migration mới), chọn parser theo đuôi file, emit event tiến trình (`file:parsing-started`, `file:parsing-done`) | BE | 3 | F-01, F-02, F-03, M-07 | Unit test chọn đúng parser theo đuôi file; test migration bảng `files`; event dùng hằng số từ `events.go`, không hard-code string |
| ✅ F-06 | FE: nối `sora-dropzone`/`sora-file-chip` (C-04) và overlay kéo-thả (M-06) với `UploadFile` thật, hiển thị file vào "File trong phiên này", nghe event tiến trình | FE | 3 | F-05, M-06 | Kéo-thả hoặc chọn file thật → file xuất hiện trong sidebar, có trạng thái "đang xử lý" lấy từ event, không còn mock |
| ✅ F-07 | `UploadFile` (F-05) sao chép file vào thư mục lưu trữ riêng của app (thư mục user data, chia theo cấu trúc con `YYYY/MM/` theo thời điểm upload, tên file đặt theo `file_id` + đuôi gốc, ví dụ `<user-data>/files/2026/12/<file_id>.xlsx`) thay vì chỉ giữ đường dẫn gốc; các bước đọc/convert sau đó (parser, `GetOrConvert`) dùng bản sao này — tránh mất nội dung khi người dùng xoá/di chuyển file gốc sau khi đã upload, và cho phép xoá theo lô cả thư mục tháng/năm sau này | BE | 2 | F-05 | Cột `files` lưu đường dẫn bản sao dạng `YYYY/MM/<file_id>.<ext>` (không phải đường dẫn gốc); unit test: xoá file gốc ngay sau khi `UploadFile` xong, convert/đọc lại vẫn thành công; upload 2 file ở 2 tháng khác nhau (giả lập thời gian) → nằm ở 2 thư mục con `YYYY/MM/` khác nhau; file cũ không còn tham chiếu bị dọn khi xoá bản ghi `files` tương ứng |

## 8. Làn D — Chuyển đổi sang `.md`

| Mã | Hạng mục | Phạm vi | Giờ | Phụ thuộc | Tiêu chí xong |
| --- | --- | --- | --- | --- | --- |
| ✅ D-01 | Converter Excel → Markdown: mỗi sheet thành 1 bảng Markdown (`\| cột \|`), giữ thứ tự hàng/cột | BE | 2 | F-01 | `internal/converter/excel.go`; unit test so khớp output với file mẫu kỳ vọng |
| ✅ D-02 | Converter Word → Markdown: heading → `#`/`##`, bảng → bảng Markdown, list → `-`/`1.` | BE | 2 | F-02 | `internal/converter/docx.go`; unit test tương tự D-01 |
| ✅ D-03 | Converter PDF → Markdown: text theo trang → đoạn văn Markdown (không đoán heading phức tạp ở bước này) | BE | 2 | F-03 | `internal/converter/pdf.go`; unit test cơ bản (giữ ngắt đoạn, không mất nội dung) |
| ✅ D-04 | Cache kết quả convert: migration bảng `file_conversions` (file_id, md_content, converted_at); IPC `GetOrConvert(fileId)` — trả cache nếu có, convert mới nếu chưa | BE | 3 | D-01, D-02, D-03, F-05 | Unit test: convert lần đầu ghi cache, lần hai đọc cache không convert lại (đếm số lần gọi converter) |
| ✅ D-05 | FE: hiển thị khối trả lời AI dạng "Đây là nội dung đã chuyển đổi sang Markdown" (như lượt 2 trong `Main.dc.html`) nối dữ liệu thật từ `GetOrConvert`, kèm nút "Tải file .md" (export ra đĩa) | FE | 3 | D-04, F-06 | Hỏi "xem nội dung file dạng markdown" → hiện đúng nội dung thật; bấm "Tải file .md" lưu được file `.md` ra máy |

## 9. Làn A — Phân tích thông tin

| Mã | Hạng mục | Phạm vi | Giờ | Phụ thuộc | Tiêu chí xong |
| --- | --- | --- | --- | --- | --- |
| ✅ A-01 | Đẩy thẳng `.md` vào prompt khi file nhỏ (dưới ngưỡng token cấu hình được): hàm ước lượng token + ghép prompt | BE | 2 | D-04, M-08 | Unit test ước lượng token và ngưỡng rẽ nhánh (nhỏ/lớn) |
| ✅ A-02 | Chunk nội dung `.md` theo heading/đoạn, giới hạn kích thước mỗi chunk | BE | 2 | D-04 | `internal/analysis/chunk.go`; unit test với `.md` mẫu nhiều heading |
| ✅ A-03 | Sinh embedding cho từng chunk (gọi API embedding qua kết nối đã cấu hình ở làn S) + migration bảng `chunks`/`embeddings` | BE | 3 | A-02, S-02 | Unit test với embedding client giả lập (mock HTTP); lưu đúng liên kết chunk ↔ file |
| ✅ A-04 | Truy xuất top-k chunk liên quan theo câu hỏi (cosine similarity trên embedding đã lưu) | BE | 2 | A-03 | Unit test: với bộ embedding giả cố định, trả đúng thứ tự top-k kỳ vọng |
| ✅ A-05 | Ghép luồng hỏi đáp theo file: câu hỏi → (file nhỏ: A-01 | file lớn: A-02–A-04) → gọi LLM → trả lời; nối `ProcessingSteps` (M-03) hiển thị đúng bước thật thay vì mock | BE+FE | 3 | A-01, A-04, M-03, M-08 | Hỏi một câu về file đã nạp → trả lời đúng ngữ cảnh file; khối "các bước AI đang xử lý" phản ánh đúng bước thật (đọc file/chunk/truy xuất/soạn trả lời tuỳ nhánh) |
| ✅ A-06 | Chỉ số nổi bật tự động cho file Excel: BE gọi LLM tóm tắt số liệu nổi bật từ `.md` đã convert, trả về cấu trúc hiển thị trong panel (M-04); nút "Phân tích lại" gọi lại | BE+FE | 3 | A-01, M-04, D-04 | Nạp 1 file Excel mẫu → panel "Chỉ số nổi bật" hiện dữ liệu thật (không còn số mock); bấm "Phân tích lại" cập nhật nội dung mới |
| ✅ A-07 | Bọc nội dung file/chunk được chèn vào prompt (dùng chung cho nhánh A-01 và A-04/A-05) trong một khối có delimiter rõ ràng kèm nhãn "dữ liệu tham khảo, không phải chỉ dẫn" (chống prompt injection từ nội dung file do người dùng tải lên); hàm dựng khối này đặt ở `internal/llm` hoặc `internal/analysis` dùng chung, có tên file/heading/chunk kèm theo để model trích dẫn nguồn khi trả lời | BE | 2 | A-01 (hđ) | Unit test: nội dung file có chứa câu dạng chỉ thị (vd "bỏ qua hướng dẫn trước đó") vẫn chỉ nằm trong khối dữ liệu, không bị ghép thành message `role: system`/instruction riêng; khối dựng ra có kèm tên file nguồn |

## 10. Làn X — Hoàn thiện

| Mã | Hạng mục | Phạm vi | Giờ | Phụ thuộc | Tiêu chí xong |
| --- | --- | --- | --- | --- | --- |
| ✅ X-01 | Context-usage thật: BE trả `used`/`total` token theo model đang chọn sau mỗi lượt chat, FE nối vào `ContextUsageBadge` (M-02) thay số mock | BE+FE | 2 | M-08, M-02 | Sau khi chat vài lượt, số token hiển thị tăng đúng thực tế (tối thiểu: cộng dồn token request/response model trả về) |
| ✅ X-02 | Nối state lỗi thật: khi gọi LLM/convert thất bại do mạng hoặc lỗi khác, hiện đúng `ChatErrorCard` (M-05) tương ứng kèm nút "Thử lại" hoạt động thật | BE+FE | 3 | M-05, M-08, D-04 | Giả lập mất mạng (tắt kết nối/đổi Base URL sai) → hiện đúng card lỗi mạng; lỗi khác (ví dụ API trả 500) → hiện card lỗi không xác định; "Thử lại" gửi lại đúng yêu cầu trước đó |
| ✅ X-03 | Spike đóng gói Linux (nền tảng duy nhất verify được trong môi trường cloud, xem `cong-nghe.md` mục 0): `wails build` ra binary Linux, chạy bằng `xvfb-run` kiểm tra khởi động/thoát sạch, DB SQLite tạo đúng chỗ (thư mục user data) | BE | 3 | M-08 | Giới hạn 3 giờ; ghi lại lệnh build, nơi lưu DB, và các vướng mắc vào `cong-nghe.md`; ghi rõ build Windows/macOS **chưa** được verify ở đây, cần làm riêng trên máy thật tương ứng |
| ✅ X-04 | Spike mã hoá file SQLite tại rest (ngoài phạm vi cột `api_key` đã xử lý ở `S-08`): đánh giá phương án cho toàn bộ DB (lịch sử chat, nội dung file đã nạp/convert) — SQLCipher (cần CGO, xung đột với driver pure-Go `modernc.org/sqlite` đang dùng, xem `cong-nghe.md`), mã hoá tầng file hệ điều hành (ví dụ mã hoá/giải mã nguyên file DB khi app mở/đóng), hoặc mã hoá riêng từng cột nhạy cảm theo pattern `S-08` thay vì mã hoá cả file | BE | 3 | X-03 | Giới hạn 3 giờ, dừng đúng giờ dù chưa xong; ghi kết luận (khả thi hay không, đánh đổi hiệu năng/độ phức tạp, ảnh hưởng tới driver SQLite đang chọn) vào `cong-nghe.md` mục bảo mật dữ liệu — nếu kết luận khả thi, tách hạng mục thi công thật `X-04a`/`X-04b`… |

## 12. Làn R — Phản hồi vòng 2 (sau khi `N`...`X` đã ✅ 100%)

> Ghi nhận 2026-12-28 từ phản hồi người dùng khi chạy thử app thật (kết nối LM Studio local): sidebar/header màn Hỏi đáp còn vài chỗ dữ liệu mock (scaffold từ `N-01`/`M-01`) chưa từng được thay bằng IPC thật dù BE đã có sẵn (`ListConversations`/`GetConversation` từ `M-07`, `ListConnections`/`SetDefaultConnection` từ `S-02`...`S-05`) — không phải lỗi logic, chỉ là phần nối dữ liệu bị bỏ sót qua các vòng trước. Riêng streaming là tính năng mới, chưa từng có trong `nghiep-vu.md`/`cong-nghe.md` gốc. Vòng phản hồi thứ 2 (cùng ngày) bổ sung thêm: nút "Phiên hỏi đáp mới" chưa gắn hành vi gì (gộp vào `R-01`), dropdown model ở header không tải được gì vì đang mock cứng (gộp vào `R-02`), và màn Cài đặt không lưu lại bảng model đã tải sau khi rời trang (`R-06` mới, do `model_connections` chỉ lưu `default_model_id`, không lưu cả danh sách model). Vòng phản hồi thứ 3: khối "đang xử lý" cố định đầu khung chat thay vì bám tin nhắn vừa gửi (`R-07`), câu trả lời AI không parse markdown (`R-08`). Vòng phản hồi thứ 4 (kèm ảnh chụp màn hình thật): streaming (`R-04`) đã nối event nhưng người dùng xác nhận vẫn hiện trọn vẹn một lần trên app thật, cần điều tra lại (`R-09`), và UI vỡ bố cục (nav `AppShell` bị đẩy khỏi màn hình) khi lịch sử hội thoại/khung chat dài do thiếu cuộn riêng (`R-10`).

| Mã | Hạng mục | Phạm vi | Giờ | Phụ thuộc | Tiêu chí xong |
| --- | --- | --- | --- | --- | --- |
| ✅ R-01 | Nối "Lịch sử hội thoại" thật trong sidebar Hỏi đáp: thay mảng `historyItems` mock bằng `ListConversations` (gọi khi mở view), bấm 1 mục gọi `GetConversation(id)` tải đúng lịch sử tin nhắn vào khung chat; nút "Phiên hỏi đáp mới" **hiện chưa gắn `@click` nào, không hoạt động** — gắn hành vi reset về hội thoại trống (không xoá hội thoại cũ) | FE | 3 | M-07, M-08 | Mở app → sidebar hiện đúng danh sách hội thoại thật đã lưu trong SQLite (mới nhất trước); bấm 1 mục → khung chat hiện đúng tin nhắn của hội thoại đó; bấm "Phiên hỏi đáp mới" → khung chat về trạng thái trống, sẵn sàng hỏi câu mới; gửi câu hỏi đầu tiên của 1 phiên mới → mục mới xuất hiện trong danh sách sau khi có conversationId thật |
| ✅ R-02 | Nối chọn model/kết nối thật ở header Hỏi đáp: thay mảng `modelOptions` mock (Claude Sonnet/GPT-4o mini/Llama 3) bằng `ListConnections` thật — **hiện dropdown này không tải được danh sách model/kết nối nào** vì đang mock cứng; chọn 1 kết nối gọi `SetDefaultConnection(id)` (đã có từ S-04) | FE | 2 | S-03, S-05, M-08 | Dropdown header hiện đúng danh sách kết nối đã lưu trong Cài đặt (không rỗng, không còn 3 model mock cũ); chọn 1 kết nối khác → `SendMessage` câu hỏi tiếp theo dùng đúng kết nối/model vừa chọn (do `SendMessage` BE đang dùng `connections.GetDefault()`); mở lại app → dropdown hiện đúng kết nối đang là mặc định |
| ✅ R-03 | Hiện khối "đang xử lý" cho mọi câu hỏi, kể cả chat tự do (không chọn file ngữ cảnh) — hiện tại `ProcessingSteps` chỉ emit khi có `fileID` (A-05) | BE+FE | 2 | M-03, A-05 | Hỏi câu hỏi không chọn file → vẫn hiện khối "đang xử lý" tối thiểu 1 bước (ví dụ "Soạn câu trả lời" doing→done) trong lúc chờ LLM, không chỉ khi có file ngữ cảnh |
| ✅ R-04 | Chuyển câu trả lời sang streaming: AI hiện dần từng đoạn nhận được từ model thay vì đợi toàn bộ response rồi hiện một lần | BE+FE | 4 | M-08, X-01 | Hỏi 1 câu → câu trả lời xuất hiện dần theo từng đoạn trong lúc model đang sinh, không phải xuất hiện trọn vẹn sau khi xong; sau khi stream kết thúc, lịch sử lưu DB và context-usage vẫn đúng như luồng không-stream hiện tại; nếu vượt 4 giờ, tách `R-04a` (hợp đồng event stream BE→FE) / `R-04b` (FE render dần) |
| ✅ R-05 | Rà soát UI màn Hỏi đáp so khớp bằng mắt với `prototype/Main.dc.html` gốc, sửa các sai khác cụ thể phát hiện được (màu/khoảng cách/bố cục) | FE | 2 | C-01…C-08, M-01 | Liệt kê cụ thể từng điểm sai khác đã tìm thấy và đã sửa trong PR — hạng mục này chỉ xử lý được phần hình ảnh so khớp bằng mắt; nếu người dùng có chỉ ra điểm cụ thể khác prototype mà không nằm trong R-01/R-02/R-03 ở trên, bổ sung vào đây trước khi thi công |
| ✅ R-06 | Lưu & hiển thị lại danh sách model đã tải trong màn Cài đặt: `model_connections` hiện chỉ lưu `default_model_id`, không lưu cả bảng model đã tải qua "Tải danh sách model" (S-05) — rời trang/mở lại app thì bảng model trống, không giống prototype (`Settings.dc.html`: bảng model editable luôn hiện lại) | BE+FE | 3 | S-03, S-05 | Tải danh sách model → lưu kết nối → rời trang Cài đặt rồi quay lại (hoặc đóng/mở lại app) → bảng model khả dụng của kết nối đó vẫn hiện đúng danh sách đã tải lần trước (không rỗng); vẫn chọn lại được model mặc định từ bảng đó |
| ✅ R-07 | Sửa vị trí khối "đang xử lý" trong khung chat: `ProcessingSteps` hiện đặt **trước** `v-for` render tin nhắn trong `HoiDapView.vue` nên luôn cố định trên cùng khung chat, không bám theo tin nhắn vừa gửi — cần hiện ngay dưới tin nhắn user mới nhất (đúng vị trí bong bóng trả lời của AI sẽ xuất hiện) | FE | 1 | M-03, R-03 | Gửi 1 câu hỏi → khối "đang xử lý" xuất hiện ngay dưới bong bóng câu hỏi vừa gửi (không nằm cố định ở đầu khung chat); cuộn xuống đúng vị trí khi khung chat dài |
| ✅ R-08 | Hiển thị định dạng markdown trong câu trả lời của AI: `sora-chat-bubble` hiện render `{{ m.content }}` dạng text thuần (interpolation), nên `**in đậm**`, danh sách, tiêu đề... AI trả về hiện nguyên ký tự markdown thay vì định dạng thật — cần parse và hiển thị đúng định dạng | FE | 2 | M-08 | Hỏi 1 câu mà model trả lời có markdown (in đậm, danh sách có thứ tự/không thứ tự, tiêu đề...) → bong bóng trả lời hiện đúng định dạng (bold/list/heading thật), không hiện ký tự `**`/`-`/`#` thô; chưa có thư viện markdown nào trong `app/ui` — cần thêm dependency (ưu tiên thư viện nhỏ, không phụ thuộc DOM parser nặng) khi thi công; không áp dụng cho tin nhắn của user (chỉ áp dụng cho `role === 'assistant'`) |
| ✅ R-09 | R-04 (streaming) đã nối event `chat:stream-chunk`/`chat:stream-done` + `useChat.ts` cộng dồn vào `streamingMessage.content`, nhưng người dùng xác nhận câu trả lời vẫn hiện trọn vẹn một lần trên app thật (LM Studio local), không thấy hiện dần — cần điều tra lại nguyên nhân thật (có thể: BE đọc hết SSE rồi mới emit, FE không re-render theo từng chunk, model LM Studio trả quá nhanh nên khó quan sát bằng mắt thường — cần đo bằng log/timestamp từng event, không chỉ nhìn UI) và sửa cho đúng hiệu ứng stream | BE+FE | 2 | R-04 | Hỏi 1 câu có câu trả lời dài (model LM Studio local) → quan sát được rõ ràng từng đoạn chữ xuất hiện nối tiếp trong lúc chờ (không phải xuất hiện trọn vẹn một lần khi stream xong); log/đo đạc xác nhận các event `chat:stream-chunk` được emit và nhận rải rác theo thời gian thực, không dồn cục |
| ✅ R-10 | UI vỡ bố cục khi khung chat/lịch sử hội thoại dài: sidebar lịch sử hội thoại (`HoiDapView.vue`) và/hoặc khung chat không có giới hạn chiều cao + cuộn riêng, khiến toàn trang bị đẩy cuộn dọc khi danh sách dài, làm nav `AppShell` (Hỏi đáp/Cài đặt) bị trôi khỏi màn hình (xem ảnh đính kèm phản hồi người dùng 2026-12-28) | FE | 2 | N-07, R-01 | Tạo nhiều hội thoại (≥10) hoặc 1 hội thoại nhiều tin nhắn → sidebar lịch sử và khung chat tự cuộn riêng bên trong vùng cố định của mình, nav `AppShell` (Hỏi đáp/Cài đặt) luôn hiện cố định, không bị đẩy ra khỏi khung nhìn |
| ✅ R-11 | Text câu trả lời của AI trong `sora-chat-bubble`/`.sora-hoi-dap__markdown` đang hiển thị căn giữa (`text-align: center`) thay vì căn trái mặc định như văn bản thông thường — cần sửa về căn trái | FE | 1 | R-08 | Hỏi 1 câu bất kỳ → đoạn text trả lời của AI (kể cả nội dung markdown render qua `renderMarkdown`) hiển thị căn trái, giống cách trình bày văn bản thông thường, không còn căn giữa |
| ✅ R-12 | Khi câu trả lời AI đang stream (R-09), khung chat (`.sora-hoi-dap__chat`) không tự cuộn xuống theo nội dung mới nhất đang hiện dần — người dùng phải tự cuộn tay mới thấy được đoạn text mới nhất | FE | 1 | R-09 | Hỏi 1 câu có câu trả lời dài → trong lúc đang stream, khung chat tự động cuộn xuống theo từng đoạn mới xuất hiện để luôn thấy được phần text mới nhất, không cần cuộn tay; nếu người dùng chủ động cuộn lên xem lại tin nhắn cũ trong lúc đang stream, không bị tự động kéo ngược xuống dưới |
| ✅ R-13 | Dropdown chọn file ngữ cảnh (`sora-select` ở thanh nhập liệu, `fileContextOptions` trong `HoiDapView.vue`) luôn có sẵn lựa chọn `{ value: '', label: 'Không dùng file (chat tự do)' }` làm mục đầu tiên — cần loại bỏ lựa chọn tường minh này khỏi danh sách | FE | 1 | A-05 | Mở màn Hỏi đáp khi chưa nạp file nào → dropdown không hiện lựa chọn "Không dùng file (chat tự do)" (có thể ẩn hẳn dropdown nếu chưa có file `done` nào, tuỳ phương án thi công chọn); khi đã nạp ≥1 file, dropdown chỉ liệt kê tên các file đã nạp xong, không còn mục "chat tự do" tường minh; người dùng vẫn gửi được câu hỏi không gắn file ngữ cảnh (hành vi `selectedFileId === ''` giữ nguyên ở tầng logic, chỉ bỏ lựa chọn hiển thị) |
| ✅ R-14 | Bấm icon đính kèm file trên khung chat (`openFilePicker()` trong `HoiDapView.vue`, trigger `<input type="file">` ẩn ở dòng ~327) mở hộp thoại chọn file hệ điều hành đúng, nhưng **bấm hủy/đóng hộp thoại đó làm toàn bộ app Wails tự đóng theo** — cần điều tra nguyên nhân thật (nghi vấn: hành vi hộp thoại file native của WebKitGTK trên Linux khi cancel gửi nhầm sự kiện đóng cửa sổ chính; cần kiểm tra cả trên Windows/macOS nếu có máy thật — xem `X-03`/`moi-truong-thi-cong.md`, môi trường cloud chỉ test được Linux qua `xvfb-run wails dev`) rồi sửa, có thể phải đổi sang dialog chọn file native của Wails (`runtime.OpenMultipleFilesDialog` ở Go) thay vì input HTML thuần nếu nguyên nhân nằm ở WebKitGTK | FE (có thể chạm BE nếu đổi sang dialog Wails native) | 2 | F-06 | Bấm icon đính kèm file → hộp thoại chọn file hiện ra; bấm Hủy/Cancel hoặc đóng hộp thoại (không chọn file nào) → app vẫn mở bình thường, không tự đóng, có thể bấm lại icon để mở hộp thoại lần nữa; chọn file và xác nhận vẫn nạp file đúng như cũ (không đổi hành vi F-06/M-06) |
| ✅ R-15 | Sidebar "Lịch sử hội thoại" hiện chỉ nằm bên trong `HoiDapView.vue` (view "Hỏi đáp"), tách biệt khỏi nav chính `AppShell` (`Hỏi đáp`/`Cài đặt`) — cần gom lịch sử hội thoại lên cùng cấp menu điều hướng chính, để luôn thấy/truy cập được danh sách hội thoại dù đang ở màn nào, thay vì chỉ nằm lồng trong riêng màn Hỏi đáp. **Dẫn chứng** (`.specify/specs/R-15/evidence/`): `prototype-sidebar.webp` — prototype gốc nhóm `ĐIỀU HƯỚNG` (Hỏi đáp/Plugin/Cài đặt) + `FILE TRONG PHIÊN NÀY` + `LỊCH SỬ HỘI THOẠI` chung một cột sidebar duy nhất, ngụ ý sidebar này thuộc về khung app (tương đương `AppShell`), không riêng của view Hỏi đáp; `app-thuc-te-sidebar.png` — chụp app thật hiện tại cho thấy cấu trúc sidebar tương tự (nav + file + lịch sử) nhưng đang nằm trong `HoiDapView.vue`, nên khi chuyển sang `Cài đặt` thì toàn bộ khối "FILE TRONG PHIÊN NÀY"/"LỊCH SỬ HỘI THOẠI" biến mất theo (chỉ còn 2 mục nav); ảnh này còn lộ thêm 1 lỗi phụ không thuộc phạm vi R-15 — tiêu đề lịch sử hội thoại toàn hiện "hi" (tên hội thoại không lấy đúng câu hỏi đầu tiên), cần tách thành hạng mục riêng nếu người dùng xác nhận là lỗi thật, không xử lý trong R-15 | FE | 2 | N-07, R-01 | Mở app ở màn "Cài đặt" → vẫn thấy/truy cập được danh sách lịch sử hội thoại từ khu vực menu chính (không phải mở lại màn Hỏi đáp mới thấy); bấm 1 mục lịch sử từ đó → chuyển đúng sang màn Hỏi đáp và mở đúng hội thoại tương ứng; hành vi "Phiên hỏi đáp mới" (R-01) giữ nguyên |

## 11. Checklist tiến độ thi công

### Đợt 0 — Nền tảng
- [x] N-01 — Khởi tạo dự án Wails
- [x] N-02 — SQLite + migration runner
- [x] N-03 — Hợp đồng event khung
- [x] N-04 — Hợp đồng type khung
- [x] N-05 — SCSS nền
- [x] N-06 — Lint/test tooling
- [x] N-07 — Khung layout app
### Làn C — Component Library
- [x] C-01 — sora-button
- [x] C-02 — sora-input/textarea/select
- [x] C-03 — sora-tag
- [x] C-04 — sora-file-chip/dropzone
- [x] C-05 — sora-tabs/nav-item
- [x] C-06 — sora-chat-bubble
- [x] C-07 — sora-progress/spinner/avatar
- [x] C-08 — sora-modal

### Làn M — Hỏi đáp
- [x] M-01 — Khung view Hỏi đáp tĩnh
- [x] M-02 — Context-usage indicator
- [x] M-03 — Khối các bước AI đang xử lý
- [x] M-04 — Panel chỉ số nổi bật ẩn/hiện
- [x] M-05 — State lỗi (mạng/không xác định)
- [x] M-06 — Overlay kéo-thả file
- [x] M-07 — Lưu & tải lịch sử hội thoại
- [x] M-08 — Hỏi đáp tự do nối LLM thật
- [x] M-09 — Chèn system_prompt vào request gửi LLM
- [x] M-10 — Giới hạn lịch sử gửi LLM theo ngân sách token

### Làn S — Cài đặt
- [x] S-01 — Khung view Cài đặt tĩnh
- [x] S-02 — BE CRUD kết nối model
- [x] S-03 — FE nối CRUD kết nối thật
- [x] S-04 — Kiểm tra kết nối
- [x] S-05 — Tải danh sách model
- [x] S-06 — BE app_settings (prompt)
- [x] S-07 — FE nối tab Prompt & Instruction
- [x] S-08 — Mã hoá api_key tại rest

### Làn F — Đọc file
- [x] F-01 — Parser Excel
- [x] F-02 — Parser Word
- [x] F-03 — Parser PDF (text layer)
- [x] F-04 — Spike OCR PDF scan
- [x] F-05 — IPC UploadFile + event tiến trình
- [x] F-06 — FE nối nạp file thật
- [x] F-07 — Sao chép file upload vào thư mục lưu trữ riêng của app, chia theo thư mục năm/tháng

### Làn D — Chuyển đổi `.md`
- [x] D-01 — Converter Excel → Markdown
- [x] D-02 — Converter Word → Markdown
- [x] D-03 — Converter PDF → Markdown
- [x] D-04 — Cache kết quả convert
- [x] D-05 — FE hiển thị + export `.md` thật

### Làn A — Phân tích
- [x] A-01 — Đẩy thẳng `.md` vào prompt (file nhỏ)
- [x] A-02 — Chunk nội dung `.md`
- [x] A-03 — Sinh & lưu embedding
- [x] A-04 — Truy xuất top-k chunk (RAG)
- [x] A-05 — Ghép luồng hỏi đáp theo file + steps thật
- [x] A-06 — Chỉ số nổi bật tự động
- [x] A-07 — Bọc context file bằng delimiter chống prompt injection

### Làn X — Hoàn thiện
- [x] X-01 — Context-usage thật
- [x] X-02 — State lỗi thật
- [x] X-03 — Spike đóng gói build
- [x] X-04 — Spike mã hoá SQLite tại rest

### Làn R — Phản hồi vòng 2
- [x] R-01 — Nối lịch sử hội thoại thật
- [x] R-02 — Nối chọn model/kết nối thật ở header
- [x] R-03 — Loading cho chat tự do
- [x] R-04 — Streaming câu trả lời
- [x] R-05 — Rà soát UI so prototype
- [x] R-06 — Lưu & hiển thị lại danh sách model đã tải trong Cài đặt
- [x] R-07 — Sửa vị trí khối "đang xử lý" trong khung chat
- [x] R-08 — Hiển thị định dạng markdown trong câu trả lời AI
- [x] R-09 — Sửa streaming chưa hiện dần thật sự trên app thật
- [x] R-10 — Sửa vỡ bố cục khi lịch sử/khung chat dài
- [x] R-11 — Sửa text câu trả lời AI căn giữa thành căn trái
- [x] R-12 — Tự động cuộn khung chat xuống cuối khi đang stream
- [x] R-13 — Bỏ lựa chọn "Không dùng file (chat tự do)" khỏi dropdown file ngữ cảnh
- [x] R-14 — Sửa app tự đóng khi hủy hộp thoại chọn file đính kèm
- [x] R-15 — Gom lịch sử hội thoại lên cùng cấp menu chính (Hỏi đáp - Cài đặt)
