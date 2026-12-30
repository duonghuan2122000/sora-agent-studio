# Log — Wiki Sora Agent Studio

## [2026-12-27] bootstrap | Tạo wiki từ docs/ của repo

Bootstrap wiki tại `wiki/` (repo `duonghuan2122000/sora-agent-studio`). Ingest 3 nguồn từ `docs/`: `nghiep-vu.md`, `cong-nghe.md`, `lo-trinh.md` (copy nguyên vào `raw/`). Tạo 5 page: `nghiep-vu-cot-loi`, `kien-truc-ky-thuat`, `moi-truong-thi-cong`, `prototype-ui`, `lo-trinh-va-lan`; `index.md` làm mục lục; `CLAUDE.md` làm schema (khi nào re-ingest, loại page nào tạo/không tạo).

Ghi chú phát hiện khi ingest: sơ đồ cây thư mục trong `docs/cong-nghe.md` mục 2 vẫn còn sót tên thư mục cũ `be/`/`fe/` (đáng lẽ đã đổi thành `core/`/`ui/` ở lần đổi tên trước) — đã sửa trực tiếp trong `docs/cong-nghe.md` trước khi ingest, để wiki không kế thừa thông tin sai.

Trạng thái dự án tại thời điểm này: giai đoạn tài liệu/kế hoạch, chưa có hạng mục nào trong `lo-trinh.md` được đánh dấu `🚧`/`✅`, chưa có code trong `app/core`/`app/ui`.

## [2026-12-27] ingest | N-01 — Khung dự án Wails

Hạng mục N-01 hoàn tất: `app/core` (Go module `sora-agent-studio/core`, wails.json, main.go, app.go) và `app/ui` (Vue 3 + Vite + TS strict từ template vue-ts). Build Linux qua với `-tags webkit2_41`; `wails dev` dưới Xvfb thoát sạch với `WAILS_DEV_ALLOWED_HOSTS=wails.localhost`. Quyết định: Vite xuất vào `app/core/frontend/dist` vì `go:embed` không vượt thư mục cha. Cập nhật: `kien-truc-ky-thuat`, `moi-truong-thi-cong`, `lo-trinh-va-lan`; raw đồng bộ `lo-trinh.md`, `cong-nghe.md`.

## [2026-12-27] ingest | N-02, N-03, N-04 — Migration runner + hợp đồng khung (chạy song song)

Ba hạng mục chạy song song qua `/sora-new-features`, mỗi hạng mục một worktree/nhánh riêng:
- **N-02** (PR #11, `feature/N-02`): SQLite + migration runner tự viết (`app/core/internal/database/migrate.go`), embed `.sql` qua `app/core/database/migrations/embed.go`, migration đầu `0001_init.sql` tạo bảng `schema_migrations`. Driver `modernc.org/sqlite` (pure Go). DB tại `os.UserConfigDir()/sora-agent-studio/app.db`, chạy migrate khi `startup()`.
- **N-03** (PR #12, `feature/N-03-v2`): `app/core/pkg/events/events.go` + `app/ui/src/shared/events.ts`, hằng số ví dụ + quy ước đặt tên (`"domain:action"`, PascalCase/UPPER_SNAKE_CASE). PR #9 (lần chạy đầu, lỗi do worktree dựa trên nhánh thiếu N-01) đã đóng, không merge.
- **N-04** (PR #10, `feature/N-04`): `app/core/pkg/types/types.go` + `app/ui/src/shared/types.ts`, struct/interface ví dụ `ExampleContract`.

Cập nhật `kien-truc-ky-thuat` (thêm mục migration runner + quy ước event/type khung), `lo-trinh-va-lan` (trạng thái N-01..N-04 ✅). `docs/lo-trinh.md`: đánh `✅ N-02`, `✅ N-03`, `✅ N-04`, tick checklist mục 11. Raw đồng bộ `lo-trinh.md`.

Lưu ý vận hành: lần chạy đầu của batch này thất bại một phần vì nhánh `master` cục bộ của session điều phối bị cũ (thiếu merge N-01 do PR merge qua GitHub API không tự fetch về local) — 2/3 agent (N-02, N-04) dừng nhầm vì tưởng N-01 chưa xong, 1 agent (N-03) tự tạo file scaffold giả đè lên. Đã sửa bằng cách `git fetch` + cập nhật `master` cục bộ trước khi tạo worktree, rồi chạy lại cả 3.

## [2026-12-27] ingest | N-05, N-06 — SCSS nền + lint/test tooling (chạy song song)

Hai hạng mục chạy song song qua `/sora-new-features` trên worktree dựa trên `master` đã có N-01..N-04:
- **N-05** (PR #14, `feature/N-05`): `app/ui/src/styles/_variables.scss` + `_mixins.scss` + `_reset.scss` + `main.scss`, giá trị màu/spacing/font trích từ quét `prototype/*.dc.html` (nền `#F7F6F2`, bề mặt `#FFFFFF`, accent `#2F7D5B`...), export qua custom property `:root`. Thêm `sass` làm dev dependency.
- **N-06** (PR #15, `feature/N-06`): `.golangci.yml` (schema v2), ESLint 9 flat config + Prettier + Vitest cho FE, `Makefile` gộp `make check` (build frontend trước vì `go:embed` cần `frontend/dist`, rồi chạy đủ 4 lệnh kiểm tra bắt buộc). Sửa 3 lỗi `errcheck` thật phát hiện trong `internal/database/migrate.go`/`migrate_test.go`.

N-07 (khung layout app) bị loại khỏi batch vì phụ thuộc N-05 chưa thỏa tại thời điểm chạy song song — sẽ chạy riêng sau khi N-05 merge.

Cập nhật `kien-truc-ky-thuat` (thêm mục SCSS nền + lint/test tooling cụ thể), `lo-trinh-va-lan` (N-01..N-06 ✅, chỉ còn N-07 trong Đợt 0). `docs/lo-trinh.md`: đánh `✅ N-05`, `✅ N-06`, tick checklist. Raw đồng bộ `lo-trinh.md`.

## [2026-12-27] ingest | N-07, C-01, C-05 — Khung layout app + component sora-button/sora-tabs (chạy song song)

Ba hạng mục chạy song song qua `/sora-new-features`:
- **N-07** (PR #19, `feature/N-07`): `AppShell.vue` (sidebar + router-view), `router/index.ts` (`vue-router@4`, hash history), 2 route `/hoi-dap`/`/cai-dat` rỗng. Xoá `HelloWorld.vue` scaffold.
- **C-01** (PR #17, `feature/C-01`): `sora-button` — props `variant`/`disabled`/`iconOnly`.
- **C-05** (PR #18, `feature/C-05`): `sora-tabs` + `sora-nav-item` — props `items`/`activeKey`, emit `update:activeKey`.

Đợt 0 (N-01..N-07) hoàn tất toàn bộ. Tạo page mới `component-library` (làn C) tổng hợp component đã xong + còn lại; cập nhật `kien-truc-ky-thuat` (mục khung layout N-07, link sang component-library), `lo-trinh-va-lan` (trạng thái Đợt 0 xong, làn C bắt đầu), `index.md`. `docs/lo-trinh.md`: đánh `✅ N-07`, `✅ C-01`, `✅ C-05`, tick checklist. Raw đồng bộ `lo-trinh.md`.

## [2026-12-27] ingest | C-02, C-03, C-06 — component sora-input/textarea/select, sora-tag, sora-chat-bubble (chạy song song)

Ba hạng mục chạy song song qua `/sora-new-features`:
- **C-02** (PR #23, `feature/C-02`): `sora-input` + `sora-textarea` + `sora-select`, mỗi loại một thư mục riêng, props `label`/`error`/`modelValue` (v-model), `sora-select` thêm `options`. Quyết định: không bọc chung một component `sora-field.vue` trừu tượng — mỗi component tự quản DOM gốc, chỉ dùng chung style `sora-field` (copy riêng từng thư mục).
- **C-03** (PR #22, `feature/C-03`): `sora-tag` — prop `tone` (`default|success|warning|danger|neutral`).
- **C-06** (PR #21, `feature/C-06`): `sora-chat-bubble` — prop `role: 'user'|'assistant'`, slot nội dung, căn trái/phải theo role.

Cập nhật `component-library` (thêm 3 component vào "Đã hoàn thành", còn lại C-04/C-07/C-08), `lo-trinh-va-lan` (trạng thái làn C: C-01,C-02,C-03,C-05,C-06 ✅). `docs/lo-trinh.md`: đánh `✅ C-02`, `✅ C-03`, `✅ C-06`, tick checklist mục 11. Raw đồng bộ `lo-trinh.md`.

## [2026-12-27] ingest | C-04, C-07, C-08 — sora-file-chip/dropzone, sora-progress/spinner/avatar, sora-modal (chạy song song)

Ba hạng mục chạy song song qua `/sora-new-features`, hoàn tất toàn bộ làn `C`:
- **C-04** (PR #27, `feature/C-04`): `sora-file-chip` (hiển thị file, nút xoá) + `sora-dropzone` (emit `drop`/`files-selected`, chỉ UI). Sửa chung `app/ui/eslint.config.js` thêm `globals.browser` (thiếu sót từ N-06, cần cho lint pass khi dùng type DOM).
- **C-07** (PR #26, `feature/C-07`): `sora-progress` (props `percent`/`label`), `sora-spinner` (dùng cho khối "đang xử lý" làn M), `sora-avatar` (props `initials`/`src`).
- **C-08** (PR #25, `feature/C-08`): `sora-modal` — props `open`, emit `close`, slot `header`/`body`/`footer`, đóng qua backdrop/nút X.

Cập nhật `component-library` (đủ 8/8 component, mục "Còn lại" trống), `lo-trinh-va-lan` (làn C hoàn tất, nêu M-01/S-01 là bước kế tiếp đủ điều kiện). `docs/lo-trinh.md`: đánh `✅ C-04`, `✅ C-07`, `✅ C-08`, tick checklist mục 11. Raw đồng bộ `lo-trinh.md`.

## [2026-12-28] ingest | M-01, S-01, S-02 — khung view Hỏi đáp/Cài đặt + BE model_connections (chạy song song)

Ba hạng mục chạy song song qua `/sora-new-features`, mở đầu làn `M` và `S` song song với một hạng mục BE độc lập:
- **M-01** (PR #30, `feature/M-01`): `app/ui/src/views/HoiDapView.vue` — sidebar (phiên mới/file/lịch sử/user), header (model select mock), khung chat (`sora-chat-bubble`) + input bar. Quyết định: sidebar view không lặp lại nav đã có ở `AppShell.vue` (N-07).
- **S-01** (PR #29, `feature/S-01`): `app/ui/src/views/CaiDatView.vue` — 2 tab (`sora-tabs`) Model & Provider / Prompt & Instruction, toàn bộ mock. Quyết định: chưa thêm bảng "Model khả dụng" (thuộc S-05).
- **S-02** (PR #31, `feature/S-02`): migration `0002_model_connections.sql` + `internal/connections/` (CRUD, unique partial index đảm bảo 1 mặc định) + IPC bind trên `App`. Quyết định bảo mật: `api_key` lưu plaintext (TODO mã hoá tại rest sau).

Tạo page mới `man-hinh-hoi-dap-cai-dat` (làn M/S) tổng hợp 2 view + BE kết nối model. Cập nhật `kien-truc-ky-thuat` (mẫu IPC bind trên `App`, quyết định plaintext api_key), `lo-trinh-va-lan` (trạng thái M-01/S-01/S-02 ✅), `index.md`. `docs/lo-trinh.md`: đánh `✅ M-01`, `✅ S-01`, `✅ S-02`, tick checklist mục 11. Raw đồng bộ `lo-trinh.md`.

## [2026-12-28] ingest | M-07, S-03, S-06 — BE lưu lịch sử, nối IPC kết nối model, BE app_settings (chạy song song)

Ba hạng mục chạy song song qua `/sora-new-features`:
- **M-07** (PR #34, `feature/M-07`): `app/core/internal/history/` (bảng `conversations`/`messages`, migration `0003_history.sql` lúc thi công). IPC `ListConversations`/`GetConversation`/`SaveMessage` bind trên `App`. Quyết định: `SaveMessage` tự tạo conversation khi `conversationId == 0`, không có IPC `CreateConversation` riêng.
- **S-03** (PR #35, `feature/S-03`): `app/ui/src/composables/useConnections.ts` (mới) + sửa `CaiDatView.vue` — bỏ mock, gọi IPC thật của S-02. Quyết định: tự bổ sung thủ công binding JS ở `wailsjs/go/main/App.d.ts`/`App.js` vì môi trường cloud không có `wails` CLI để generate.
- **S-06** (PR #33, `feature/S-06`): `app/core/internal/settings/` (bảng `app_settings`, migration `0003_app_settings.sql`). IPC `GetSetting`/`SaveSetting` bind trên `App`, seed `system_prompt` mặc định (nội dung tự soạn).

**Lưu ý vận hành phát hiện khi gộp**: M-07 và S-06 (chạy song song, không thấy nhau) đều chọn số version migration `0003` — trùng khoá chính `schema_migrations.version`. Đã đổi migration của M-07 thành `0004_history.sql` ngay trên nhánh `feature/M-07` trước khi merge (không đổi S-06, giữ `0003_app_settings.sql`).

Cập nhật `man-hinh-hoi-dap-cai-dat` (thêm 3 hạng mục + mục "Lưu ý vận hành" về trùng version migration), `kien-truc-ky-thuat` (quy ước composable `app/ui/src/composables/`, giới hạn môi trường không có `wails` CLI), `lo-trinh-va-lan` (trạng thái làn M/S). `docs/lo-trinh.md`: đánh `✅ M-07`, `✅ S-03`, `✅ S-06`, tick checklist mục 11. Raw đồng bộ `lo-trinh.md`.

## [2026-12-28] ingest | Batch M-02, M-05, S-04

Ingest wiki-note của 3 hạng mục: M-02 (ContextUsageBadge, compose lại sora-progress), M-05 (SoraChatErrorCard, 2 biến thể network/unknown), S-04 (IPC TestConnection, mẫu kết quả {ok, message} thay vì throw error — dùng chung endpoint GET /models với S-05 sắp tới).

Cập nhật `man-hinh-hoi-dap-cai-dat` (thêm 3 mục đã hoàn thành), `kien-truc-ky-thuat` (mẫu IPC trả {ok, message} cho lỗi nghiệp vụ), `lo-trinh-va-lan` (trạng thái làn M/S). `docs/lo-trinh.md`: đánh `✅ M-02`, `✅ M-05`, `✅ S-04`, tick checklist mục 11. Raw đồng bộ `lo-trinh.md`.

## [2026-12-28] ingest | Đính chính thuật ngữ: method binding Wails thay cho "IPC"

Theo yêu cầu đối chiếu với tài liệu Wails tại wails.io/features/bindings/methods/ (phát hiện đây là tài liệu Wails v3 — khái niệm "Services", project đang dùng Wails v2.17.4). Kết luận: cơ chế giao tiếp Core↔UI hiện tại **không phải** một lớp IPC tự viết, mà là **method binding gốc của Wails v2** (bind trực tiếp trên struct `App`). Quyết định: giữ nguyên Wails v2, không nâng cấp v3 (đổi mô hình lớn, cần CLI `wails3` không có trong môi trường cloud) — chỉ đính chính thuật ngữ trong docs/wiki.

Cập nhật `docs/cong-nghe.md` mục 2 (tiêu đề + nội dung, có hộp ghi chú đính chính) và mục 6/7/8 (đổi "IPC" → "method binding" ở các chỗ mô tả cơ chế); `docs/lo-trinh.md` mục 1 (thêm ghi chú). Wiki: `kien-truc-ky-thuat.md` (sửa heading + thêm ghi chú đính chính, giải thích khác biệt với Services của Wails v3), `index.md` (mô tả lại mục kien-truc-ky-thuat). Raw đồng bộ `cong-nghe.md`, `lo-trinh.md`.

## [2026-12-28] ingest | Batch F-01, F-02, F-03 — Parser Excel/Word/PDF (chạy song song, mở đầu làn F)

Ba hạng mục chạy song song qua `/sora-new-features`, tất cả `internal/parser/`, chưa export qua IPC (sẽ nối ở F-05):
- **F-01** (PR #46, `feature/F-01`): `ParseExcel(path) ([]Sheet, error)` — `.xlsx` qua dependency mới `github.com/xuri/excelize/v2`, `.csv` qua `encoding/csv`. Pad ô trống cuối hàng theo cột dài nhất của sheet.
- **F-02** (PR #48, `feature/F-02`): `ParseDocx(path) ([]Block, error)` — đọc `.docx` thuần stdlib (`archive/zip` + `encoding/xml`, không thêm dependency), token-by-token giữ đúng thứ tự heading/paragraph/list/table. Heading nhận qua style id khớp `Heading<1-6>`.
- **F-03** (PR #47, `feature/F-03`): `ParsePDF(path) ([]Page, error)` — dependency mới pure-Go `github.com/ledongthuc/pdf` (không cgo). Chỉ xử lý text layer; trang PDF scan trả `Text: ""`, không coi là lỗi.

Cập nhật `nghiep-vu-cot-loi` (mục 2 — đã có parser Excel/Word/PDF text layer, cập nhật ghi chú rủi ro OCR), `kien-truc-ky-thuat` (thêm mục "Parser file (làn F)" tổng hợp 3 hạng mục), `lo-trinh-va-lan` (làn F bắt đầu, F-01..F-03 ✅), `index.md`. `docs/lo-trinh.md`: đánh `✅ F-01`, `✅ F-02`, `✅ F-03`, tick checklist mục 11. Raw đồng bộ `lo-trinh.md`.

## [2026-12-28] ingest | Batch D-01, D-02, D-03 — Converter Excel/Word/PDF → Markdown (chạy song song, mở đầu làn D)

Ba hạng mục chạy song song qua `/sora-new-features`, package mới `internal/converter/` song song với `internal/parser/`, mỗi converter nhận trực tiếp struct parser tương ứng (F-01/F-02/F-03) làm input:
- **D-01** (PR #52, `feature/D-01`): `SheetsToMarkdown([]parser.Sheet) string` — mỗi sheet → heading + bảng Markdown, escape `|`/xuống dòng trong ô, sheet rỗng chỉ giữ heading.
- **D-02** (PR #50, `feature/D-02`): `ConvertDocxToMarkdown([]parser.Block) string` — headingN → `#`×N, list luôn render `- ` (shortcut: chưa phân biệt numbered/bullet), table → bảng Markdown chuẩn.
- **D-03** (PR #51, `feature/D-03`): `PDFToMarkdown([]parser.Page) string` — nối text theo trang thành đoạn văn, tách đoạn qua 2+ dòng trống, không đoán heading.

Cập nhật `kien-truc-ky-thuat` (thêm mục "Converter sang Markdown (làn D)"), `lo-trinh-va-lan` (làn D bắt đầu, D-01..D-03 ✅), `index.md`. `docs/lo-trinh.md`: đánh `✅ D-01`, `✅ D-02`, `✅ D-03`, tick checklist mục 11. Raw đồng bộ `lo-trinh.md`.

## [2026-12-28] ingest | Batch M-04, F-04, F-05 — panel chỉ số nổi bật, spike OCR, IPC UploadFile (chạy song song)

Ba hạng mục chạy song song qua `/sora-new-features`:
- **M-04** (PR #55, `feature/M-04`): panel "Chỉ số nổi bật" ẩn/hiện trong `HoiDapView.vue` (`useInsightPanel.ts` mới, composable `ref` cục bộ — không dùng Pinia vì `app/ui` chưa có dependency này và nhu cầu chỉ 1 boolean). Nút "Phân tích lại" chỉ UI tĩnh, chờ A-06.
- **F-04** (PR #54, `feature/F-04`, spike 3 giờ): đánh giá OCR cho PDF scan — kết luận **khả thi** với `tesseract-ocr` qua CLI (`os/exec`, tránh CGO), nhận dạng đúng 100% trên ảnh text sạch có dấu tiếng Việt, < 1s/trang; chưa thử ảnh scan thật, rủi ro đóng gói đa nền tảng còn mở (X-03). Kết luận ghi trực tiếp vào `docs/nghiep-vu.md` mục 3.2 (ngoại lệ cho phép theo mô tả hạng mục).
- **F-05** (PR #56, `feature/F-05`): IPC `App.UploadFile(path)` — `internal/files/` (chọn parser theo đuôi, ghi metadata bảng `files` mới, migration `0005_files.sql`), event `file:parsing-started`/`file:parsing-done`, type `FileRecord`. Chưa giữ nội dung đã parse (D-04 sẽ convert+cache).

Cập nhật `man-hinh-hoi-dap-cai-dat` (thêm M-04 vào "Đã hoàn thành", cập nhật "Còn lại"), `nghiep-vu-cot-loi` (kết luận spike OCR F-04), `kien-truc-ky-thuat` (thêm mục "IPC nạp file (F-05)" và "Quy ước state cục bộ view: composable ref vs Pinia"), `lo-trinh-va-lan` (trạng thái M/F/D), `index.md`. `docs/lo-trinh.md`: đánh `✅ M-04`, `✅ F-04`, `✅ F-05`, tick checklist mục 11. Raw đồng bộ `lo-trinh.md`. `docs/nghiep-vu.md` mục 3.2 được PR riêng của F-04 (#54) cập nhật trực tiếp (ngoại lệ cho phép) — `raw/nghiep-vu.md` sẽ đồng bộ ở lần ingest kế tiếp sau khi PR đó merge vào `master`.

## [2026-12-28] ingest | Batch M-03, S-05, S-07

Ingest wiki-note của 3 hạng mục: M-03 (ProcessingSteps.vue — khối "các bước AI đang xử lý", mở/thu gọn, icon theo trạng thái), S-05 (IPC ListRemoteModels, parse cả 2 dạng response OpenAI/Ollama, dùng chung `buildModelsRequest` với S-04), S-07 (nối tab Prompt & Instruction qua GetSetting/SaveSetting đã có từ S-06, không cần IPC riêng). Làn `S` (Cài đặt) hoàn tất toàn bộ S-01…S-07.

Cập nhật `man-hinh-hoi-dap-cai-dat` (thêm 3 mục đã hoàn thành, mục "Còn lại" không còn hạng mục làn S), `kien-truc-ky-thuat` (quy ước component nghiệp vụ không prefix `sora-*` vs UI control dùng chung), `lo-trinh-va-lan` (trạng thái làn M/S). `docs/lo-trinh.md`: đánh `✅ M-03`, `✅ S-05`, `✅ S-07`, tick checklist mục 11. Raw đồng bộ `lo-trinh.md`.

Lưu ý phát hiện khi làm S-05 (không thuộc phạm vi batch này, cần theo dõi riêng): `npm run build`/`wails build` đang lỗi từ trước — thiếu SCSS mixin trong `sora-button.scss` — đã xác nhận lỗi tồn tại sẵn trên `master`, không do S-05 gây ra.

## [2026-12-28] ingest | Batch M-06, S-08, D-04

Ingest wiki-note của 3 hạng mục: M-06 (overlay kéo-thả `sora-drag-overlay` + composable `useFileDragOverlay` đếm `dragDepth` tránh nhấp nháy), S-08 (mã hoá `api_key` tại rest bằng AES-256-GCM, package `internal/crypto`, master key riêng ngoài DB, migration legacy tự động một lần), D-04 (cache convert bảng `file_conversions` + IPC `GetOrConvert`, tái dùng converter D-01/D-02/D-03).

Cập nhật `kien-truc-ky-thuat` (thêm mục "Cache convert + overlay kéo-thả", mục "Mã hoá dữ liệu tại rest", sửa câu plaintext đã lỗi thời ở mục SQLite), `man-hinh-hoi-dap-cai-dat` (thêm M-06/S-08 vào "Đã hoàn thành", "Còn lại" chỉ còn M-08), `lo-trinh-va-lan` (trạng thái làn M/S/F/D). `docs/lo-trinh.md`: đánh `✅ M-06`, `✅ S-08`, `✅ D-04`, tick checklist mục 11. Raw đồng bộ `lo-trinh.md`.

## [2026-12-28] ingest | Batch M-08, F-06, A-02

Ingest wiki-note của 3 hạng mục: M-08 (nối Hỏi đáp tự do với LLM thật qua package `internal/llm`, IPC `SendMessage`, không streaming — làn M hoàn tất toàn bộ), F-06 (nối IPC `UploadFile` thật vào sidebar "File trong phiên này", trạng thái theo event khớp `file.id` — làn F hoàn tất toàn bộ), A-02 (chunk Markdown theo heading/đoạn, package mới `internal/analysis`).

Cập nhật `kien-truc-ky-thuat` (thêm mục "Hỏi đáp nối LLM thật + nạp file thật", "Chunk nội dung Markdown", ghi nhận xung đột merge thật giữa M-08/F-06 ở `HoiDapView.vue` và fix phụ mixin SCSS từ M-08), `man-hinh-hoi-dap-cai-dat` (3 mục đã hoàn thành, làn M/F hoàn tất), `lo-trinh-va-lan` (trạng thái làn M/F/D/A). `docs/lo-trinh.md`: đánh `✅ M-08`, `✅ F-06`, `✅ A-02`, tick checklist mục 11. Raw đồng bộ `lo-trinh.md`.

## [2026-12-28] ingest | Batch D-05, A-03, X-03
- D-05: FE hiển thị khối markdown thật (nối GetOrConvert, D-04) + export `.md` qua dialog hệ điều hành; message hiển thị cục bộ, không lưu DB.
- A-03: package `internal/embedding` sinh & lưu embedding cho chunk (A-02) qua API embedding đã cấu hình ở làn S; bảng `chunks`/`embeddings` (migration 0007).
- X-03: verify đóng gói Linux (`wails build` + `xvfb-run`), cài CLI `wails` trong môi trường cloud — nay có thể generate binding thật thay vì sửa tay.
- Trang đụng tới: kien-truc-ky-thuat.md, moi-truong-thi-cong.md, man-hinh-hoi-dap-cai-dat.md, lo-trinh-va-lan.md, index.md.

## [2026-12-28] ingest | Batch F-07, A-04, X-04 (chạy song song)

Ba hạng mục chạy song song qua `/sora-new-features`, mỗi hạng mục một worktree/nhánh riêng (chế độ `--batch`, chưa sửa `docs/lo-trinh.md`/`wiki/`):
- **F-07** (PR #78, `feature/F-07`): khép lại làn F — `UploadFile` nay copy file nguồn vào thư mục user data riêng (`<user-data>/sora-agent-studio/files/YYYY/MM/<file_id>.<ext>`), cột `files.path` trỏ bản sao (không còn đường dẫn gốc); `files.Repository.Delete` mới dọn file vật lý khi xoá bản ghi.
- **A-04** (PR #77, `feature/A-04`): `(*embedding.Repository).TopKChunks` — truy xuất top-k chunk theo cosine similarity trên embedding đã lưu (A-03), cùng gói `embedding`, tolerant với vector hỏng/norm 0.
- **X-04** (PR #76, `feature/X-04`, spike 3 giờ): đánh giá 3 phương án mã hoá toàn bộ SQLite tại rest — SQLCipher không khả thi (xung đột CGO với `modernc.org/sqlite`), mã hoá tầng OS không khuyến nghị tự xây, mã hoá riêng cột theo pattern S-08 khả thi/khuyến nghị. Đề xuất `X-04a`/`X-04b` thi công thật sau. Kết luận ghi trực tiếp vào `docs/cong-nghe.md` mục bảo mật dữ liệu (PR riêng #76 cập nhật trực tiếp, ngoại lệ cho phép như F-04 trước đây).

Cập nhật `kien-truc-ky-thuat` (3 mục mới: "Lưu trữ bản sao file upload (F-07)", "Truy xuất top-k chunk theo câu hỏi (A-04)", "Spike mã hoá SQLite tại rest (X-04)"), `nghiep-vu-cot-loi` (mục Phân tích — nêu rõ còn thiếu A-05 để ghép RAG vào luồng hỏi đáp), `lo-trinh-va-lan` (trạng thái làn F hoàn tất toàn bộ, làn A có A-02/A-03/A-04 ✅, làn X có X-03/X-04 ✅), `index.md`. `docs/lo-trinh.md`: đánh `✅ F-07`, `✅ A-04`, `✅ X-04`, tick checklist mục 11. Raw đồng bộ `lo-trinh.md`, `cong-nghe.md` (mục bảo mật dữ liệu, theo thay đổi của PR #76).

## [2026-12-28] ingest | Batch A-01, M-09, X-01 (chạy song song)

Ba hạng mục chạy song song qua `/sora-new-features`, mỗi hạng mục một worktree/nhánh riêng (chế độ `--batch`, chưa sửa `docs/lo-trinh.md`/`wiki/`):
- **A-01** (PR #80, `feature/A-01`): package `internal/analysis` thêm `prompt.go` — `EstimateTokens` (~4 ký tự/token), `IsSmallFile` (ngưỡng mặc định 4000 token), `BuildDirectPrompt` (ghép `.md` đã convert + câu hỏi thành prompt). Chưa gọi từ `App.SendMessage` — để `A-05` ghép sau.
- **M-09** (PR #81, `feature/M-09`): `App.SendMessage` đọc `system_prompt` (S-06) qua `settings.Repository.Get`, chèn thành message `role: "system"` đầu `chatHistory` khi khác rỗng. Làn M hoàn tất toàn bộ (chỉ còn `M-10`).
- **X-01** (PR #82, `feature/X-01`): `App.SendMessage` đổi kiểu trả về sang `types.ChatReply{Message, ContextUsage{Used, Total}}`; `llm.Chat` trả thêm `UsageTokens` (đọc `usage.total_tokens` nếu provider trả, fallback `llm.EstimateTokens`); `total` tạm cố định `defaultContextWindow = 8192`. FE `useChat.ts`/`HoiDapView.vue` nối `ContextUsageBadge` (M-02) với số thật.

**Xung đột cần resolve thủ công lúc merge**: M-09 và X-01 cùng sửa thân hàm `App.SendMessage` trong `app/core/app.go` (M-09 chèn đoạn `system_prompt`; X-01 đổi toàn bộ chữ ký + return thành `ChatReply`) — PR #81 và #82 sẽ conflict khi merge PR thứ hai; giữ cả 2 phần khi resolve. Không tự merge trong lượt `/sora-new-features` này.

Cập nhật `kien-truc-ky-thuat` (ghi chú cập nhật hợp đồng `SendMessage` cho M-09+X-01, mục mới "Hàm ước lượng token + ghép prompt file nhỏ (A-01)"), `nghiep-vu-cot-loi` (system_prompt chèn thật, context-usage là số thật), `lo-trinh-va-lan` (làn M hoàn tất trừ M-10, làn A có thêm A-01 nên A-05 đủ điều kiện, làn X có thêm X-01, ghi chú xung đột M-09/X-01), `index.md`. `docs/lo-trinh.md`: đánh `✅ A-01`, `✅ M-09`, `✅ X-01`, tick checklist mục 11. Raw đồng bộ `lo-trinh.md`.

## [2026-12-28] ingest | Batch A-06, A-07, M-10 (chạy song song)

Ba hạng mục chạy song song qua `/sora-new-features`, mỗi hạng mục một worktree/nhánh riêng (chế độ `--batch`, chưa sửa `docs/lo-trinh.md`/`wiki/`), **không có xung đột file** lần này:
- **A-06** (PR #86, `feature/A-06`): IPC mới `App.AnalyzeHighlights(fileID)` — lấy `.md` qua `GetOrConvert` (D-04), `analysis.BuildHighlightPrompt`/`ParseHighlightResult` (gói mới `highlight.go`), gọi LLM không cache. Type `HighlightCard`/`HighlightResult`. FE `useHighlights.ts` nối panel "Chỉ số nổi bật" (M-04) với dữ liệu thật, tự chọn file Excel mới nhất `done` trong phiên. Không dùng `BuildReferenceBlock` của A-07 (chạy song song, chưa merge lúc implement) — tự ghép prompt đơn giản. Không đụng `App.SendMessage`.
- **A-07** (PR #84, `feature/A-07`): `analysis.BuildReferenceBlock(sourceName, heading, content string) string` trong `prompt.go` — bọc nội dung file/chunk bằng delimiter rõ ràng kèm tên nguồn, chống prompt injection. Không sửa `BuildDirectPrompt` (A-01) đã có. Shortcut ghi nhận: chưa escape chuỗi trùng delimiter trong nội dung file.
- **M-10** (PR #85, `feature/M-10`): `App.SendMessage` thêm `trimHistoryToTokenBudget` + hằng số `defaultHistoryTokenBudget = 4096` — cắt message cũ nhất trong lịch sử hội thoại (không tính system) khi vượt ngưỡng, luôn giữ system prompt và câu hỏi mới nhất. Khép lại làn M (M-01…M-10 ✅ toàn bộ).

Phát hiện khi làm A-06 (ghi chú, không sửa trong PR này): `HoiDapView.spec.ts` có 1 test thất bại pre-existing (mock `SendMessage` sai hình dạng so với `ChatReply` thật từ X-01) — không liên quan A-06, chưa sửa.

Cập nhật `kien-truc-ky-thuat` (2 mục mới: "Bọc context file chống prompt injection (A-07)", "Chỉ số nổi bật tự động cho file Excel (A-06)"; bổ sung đoạn giới hạn lịch sử M-10 vào mục hợp đồng `SendMessage`), `nghiep-vu-cot-loi` (mục Phân tích — A-06/A-07; mục Hỏi đáp — giới hạn token M-10), `lo-trinh-va-lan` (làn M hoàn tất toàn bộ, làn A thêm A-06/A-07, chỉ còn A-05; ghi chú không xung đột lần này), `index.md`. `docs/lo-trinh.md`: đánh `✅ A-06`, `✅ A-07`, `✅ M-10`, tick checklist mục 11. Raw đồng bộ `lo-trinh.md`.

## [2026-12-28] ingest | A-05 — Hỏi đáp theo file đã nạp (ngữ cảnh thật + các bước xử lý thật)

`App.SendMessage` thêm tham số `fileID int64` (0 = chat tự do, giữ nguyên hành vi cũ). Khi có
file: nhỏ (`analysis.IsSmallFile`) đưa thẳng nội dung qua `BuildReferenceBlock` (A-01 + A-07);
lớn chunk+embed **một lần duy nhất** (`embedding.Repository.HasChunks` mới, tránh re-embed toàn
file mỗi câu hỏi) rồi lấy top-3 chunk liên quan nhất qua `TopKChunks` (A-02–A-04). Event mới
`events.ChatProcessingStep` phát từng bước xử lý thật ("Đọc nội dung file" → ["Tìm đoạn liên
quan" nếu file lớn] → "Soạn câu trả lời"). FE: component `ProcessingSteps.vue` (có sẵn từ M-03,
chưa dùng ở đâu) nay được `HoiDapView.vue` render thật qua `useChat.ts` (thêm `processingSteps`,
lắng nghe event, reset mỗi lần gửi câu hỏi mới); `ProcessingStep`/`ProcessingStepStatus` chuyển
sang `shared/types.ts` dùng chung. `HoiDapView.vue` thêm dropdown chọn 1 file làm ngữ cảnh câu
hỏi tiếp theo (mặc định không dùng file).

A-05 là hạng mục áp chót của làn `A` (Phân tích) — làn `A` nay ✅ toàn bộ (A-01…A-07). Toàn bộ
`docs/lo-trinh.md` chỉ còn đúng 1 hạng mục chưa làm: `X-02` (state lỗi thật).

Cập nhật `kien-truc-ky-thuat` (hợp đồng `SendMessage` mới nhất + event `ChatProcessingStep`),
`nghiep-vu-cot-loi` (năng lực phân tích hoàn chỉnh toàn bộ A-01…A-07), `lo-trinh-va-lan` (làn A
✅ toàn bộ, chỉ còn X-02 cho cả repo), `index.md`. `docs/lo-trinh.md`: đánh `✅ A-05`, tick
checklist mục 11. Raw đồng bộ `lo-trinh.md`.

## [2026-12-28] ingest | X-02 — State lỗi thật cho câu hỏi trong màn Hỏi đáp

Nguồn: `.specify/specs/X-02/spec.md`, `plan.md`, `tasks.md`, `evidence/testcases.md`.

Tóm tắt: khi gửi câu hỏi (`SendMessage`) thất bại, `HoiDapView.vue` nay hiện đúng `SoraChatErrorCard` (component có sẵn từ `M-05`, hai loại `network`/`unknown`, chưa từng được nối vào view nào cho tới hạng mục này) thay vì dòng chữ lỗi trần. Phân loại lỗi làm thuần ở FE — `classifyChatError` trong `useChat.ts`, dựa trên chuỗi con có sẵn trong message lỗi BE trả về (`"hết thời gian chờ"`/`"không kết nối được"` → `network`, còn lại → `unknown`) — không đổi hợp đồng `SendMessage`, không sửa BE. `useChat.ts` thêm `errorKind`, `lastFailed` và `retry()`: tách thân gửi của `send()` thành `doSend(text, fileID)` dùng chung, để `retry()` gửi lại đúng câu hỏi/fileID vừa thất bại mà không tạo thêm bong bóng câu hỏi trùng.

Page đã cập nhật: `kien-truc-ky-thuat.md` (ghi chú kỹ thuật X-02), `nghiep-vu-cot-loi.md` (năng lực hỏi đáp: state lỗi nay thật), `lo-trinh-va-lan.md` (làn X đã ✅ toàn bộ — khép lại toàn bộ `docs/lo-trinh.md`), `index.md`.

**X-02 là hạng mục cuối cùng chưa làm trong toàn bộ `docs/lo-trinh.md`. Sau hạng mục này, toàn bộ lộ trình đã hoàn thành 100%** — cần cập nhật `docs/lo-trinh.md`: đánh `✅ X-02`, tick checklist mục 11, sync `wiki/raw/lo-trinh.md`.

## [2026-12-28] ingest | R-01, R-02, R-06 — phản hồi vòng 2 người dùng

Nguồn: `.specify/specs/R-01/wiki-note.md`, `.specify/specs/R-02/wiki-note.md`, `.specify/specs/R-06/wiki-note.md` (chạy song song qua `/sora-new-features`, mỗi hạng mục 1 worktree/PR riêng: #94, #93, #95).

Tóm tắt:
- **R-01**: nối "Lịch sử hội thoại" thật trong sidebar Hỏi đáp (`useChat.ts` thêm `loadConversation`/`reset`, `HoiDapView.vue` nạp `historyItems` qua `ListConversations()` thật) và gắn `@click` còn thiếu cho nút "Phiên hỏi đáp mới".
- **R-02**: nối dropdown model/kết nối thật ở header Hỏi đáp — tái dùng composable có sẵn `useConnections`, chọn kết nối gọi ngay `SetDefaultConnection`.
- **R-06**: thêm migration `0008_model_connections_available_models.sql` (cột JSON lưu danh sách model đã tải), `CaiDatView.vue` nạp lại bảng model khi sửa kết nối đã lưu thay vì luôn rỗng.

Cả 3 đều là phần nối dữ liệu/mock còn sót từ các vòng trước (M-07/M-08/S-03/S-04/S-05), không phải lỗi logic mới. R-03 (loading chat tự do), R-04 (streaming), R-05 (rà soát UI) của làn `R` vẫn chưa làm.

Page đã cập nhật: `man-hinh-hoi-dap-cai-dat.md` (mục "Đã hoàn thành" + "Còn lại"), `kien-truc-ky-thuat.md` (section mới "Làn R — Phản hồi vòng 2"), `lo-trinh-va-lan.md` (trạng thái tiến độ). Đã cập nhật `docs/lo-trinh.md`: đánh `✅ R-01`/`✅ R-02`/`✅ R-06`, tick checklist mục 11 (Làn R), sync `wiki/raw/lo-trinh.md`.

## [2026-12-28] ingest | R-07, R-08 — phản hồi vòng 3 người dùng

Nguồn: `.specify/specs/R-07/wiki-note.md`, `.specify/specs/R-08/wiki-note.md` (chạy song song qua `/sora-new-features`, mỗi hạng mục 1 worktree/PR riêng: #102, #103).

Tóm tắt:
- **R-07**: `ProcessingSteps` trong `HoiDapView.vue` di chuyển từ trước `v-for` tin nhắn xuống sau khối đóng `v-for` — khối "đang xử lý" nay bám theo tin nhắn vừa gửi thay vì cố định đầu khung chat. Thuần vị trí template, không đổi `useChat.ts`/BE.
- **R-08**: thêm render markdown thật cho câu trả lời AI qua `marked`+`dompurify` (sanitize bắt buộc trước `v-html`, vì nội dung từ LLM không đáng tin tuyệt đối) — chỉ áp dụng `role === 'assistant'`, không áp dụng tin nhắn user và nhánh xem file `.md` gốc (`m.markdownFile`, D-05). Quy ước mới: `marked`+`dompurify` là cặp thư viện chuẩn cho mọi nhu cầu render markdown LLM trả về ở `app/ui`.

Ghi nhận thêm (không sửa trong các PR trên, ngoài phạm vi): test có sẵn `HoiDapView.spec.ts > "hiện panel Chỉ số nổi bật..."` vẫn fail từ trước (mock `sendMessageMock` sai hình dạng so với cách `useChat.ts` đọc `reply.message`) — xác nhận lại bằng `git stash`, không liên quan R-07/R-08.

Page đã cập nhật: `man-hinh-hoi-dap-cai-dat.md` (mục "Đã hoàn thành" + "Còn lại"), `kien-truc-ky-thuat.md` (bổ sung R-07/R-08 vào section "Làn R"), `lo-trinh-va-lan.md` (trạng thái tiến độ). Đã cập nhật `docs/lo-trinh.md`: đánh `✅ R-07`/`✅ R-08`, tick checklist mục 11 (Làn R), sync `wiki/raw/lo-trinh.md`.

## [2026-12-28] ingest | R-09, R-10 — khép lại làn R

Nguồn: `.specify/specs/R-09/wiki-note.md`, `.specify/specs/R-10/wiki-note.md` (chạy song song qua `/sora-new-features`, mỗi hạng mục 1 worktree/PR riêng: #106, #105).

Tóm tắt:
- **R-09**: bug streaming không hiện dần trên app thật — nguyên nhân thật ở FE, không phải BE. BE (`llm.ChatStream`/`App.SendMessage`) emit `chat:stream-chunk` đúng từng dòng SSE. FE `useChat.ts` giữ bong bóng tạm qua biến closure trỏ object thường (`streamingMessage`), mutate trực tiếp không đi qua proxy reactive của `messages.value` nên Vue không track/trigger, DOM chỉ nhảy 1 lần khi resolve. Sửa: đổi sang `streamingIndex` trỏ vào `messages.value[index]`. Quy ước mới: luôn mutate qua chỉ số trong mảng reactive khi cộng dồn dữ liệu streaming, không giữ closure object thường.
- **R-10**: UI vỡ bố cục khi lịch sử/khung chat dài — nguyên nhân là `AppShell`/`HoiDapView` dùng `min-height` thay vì `height` nên không khoá chiều cao, toàn trang bị đẩy cuộn thay vì chỉ vùng con cuộn riêng. Sửa thuần CSS: khoá `height` + `overflow: hidden` ở container cha, `min-height: 0` cho vùng con cần cuộn. Quy ước mới: container cha của vùng cần cuộn riêng phải khoá `height` (không `min-height`) + `overflow: hidden`.

Ghi nhận thêm (không sửa, ngoài phạm vi): test có sẵn `HoiDapView.spec.ts > "hiện panel Chỉ số nổi bật..."` vẫn fail từ trước, không liên quan R-09/R-10 (đã xác nhận lại bằng git stash ở cả 2 agent).

Page đã cập nhật: `man-hinh-hoi-dap-cai-dat.md` (mục "Đã hoàn thành" + "Còn lại" — làn R nay xong hết), `kien-truc-ky-thuat.md` (bổ sung R-09/R-10 vào section "Làn R"), `lo-trinh-va-lan.md` (trạng thái tiến độ — làn R ✅ toàn bộ). Đã cập nhật `docs/lo-trinh.md`: đánh `✅ R-09`/`✅ R-10`, tick checklist mục 11 (Làn R), sync `wiki/raw/lo-trinh.md`. Làn `R` nay đã hoàn tất toàn bộ (R-01…R-10).

## [2026-12-28] ingest | R-11, R-12, R-13 — tiếp tục phản hồi người dùng

Nguồn: `.specify/specs/R-12/wiki-note.md`, `.specify/specs/R-13/wiki-note.md` (do agent ghi); `.specify/specs/R-11/wiki-note.md` (ghi bổ sung khi gộp batch, agent R-11 không tạo file do thi công trực tiếp không qua pipeline spec/plan/task). Chạy song song qua `/sora-new-features`, mỗi hạng mục 1 worktree/PR riêng: #108 (R-11), #109 (R-13), #110 (R-12).

Tóm tắt:
- **R-11**: text câu trả lời AI căn giữa thay vì căn trái — root cause ở `app/ui/src/style.css` (file template scaffold Vite/Wails còn sót `text-align: center` trên `html`/`#app`, cascade xuống mọi text con), không phải ở component. Xoá hẳn 2 dòng rule.
- **R-12**: khung chat không tự cuộn khi AI đang trả lời stream — thêm `watch` trên tin nhắn đang cộng dồn, chỉ tự cuộn khi người dùng đang ở gần đáy (`< 80px`), không ghi đè khi người dùng chủ động cuộn lên xem tin cũ.
- **R-13**: bỏ lựa chọn "Không dùng file (chat tự do)" tường minh khỏi dropdown chọn file ngữ cảnh — ẩn hẳn dropdown khi chưa có file `done` nào; hành vi logic chat tự do (`selectedFileId === ''`) giữ nguyên.

Ghi nhận thêm (không sửa, ngoài phạm vi): test có sẵn `HoiDapView.spec.ts > "hiện panel Chỉ số nổi bật..."` vẫn fail từ trước, không liên quan 3 hạng mục trên (đã xác nhận lại bằng git stash ở từng agent).

Page đã cập nhật: `man-hinh-hoi-dap-cai-dat.md` (mục "Đã hoàn thành" + "Còn lại" — làn R chỉ còn R-14, R-15), `kien-truc-ky-thuat.md` (bổ sung R-11/R-12/R-13 vào section "Làn R"), `lo-trinh-va-lan.md` (trạng thái tiến độ). Đã cập nhật `docs/lo-trinh.md`: đánh `✅ R-11`/`✅ R-12`/`✅ R-13`, tick checklist mục 11, sync `wiki/raw/lo-trinh.md`.

## [2026-12-28] ingest | R-14, R-15 — khép lại toàn bộ làn R

Nguồn: `.specify/specs/R-14/wiki-note.md`, `.specify/specs/R-15/wiki-note.md`. Chạy song song qua `/sora-new-features`, mỗi hạng mục 1 worktree/PR riêng: #112 (R-14), #113 (R-15). PR #113 bị conflict với #112 (cả hai cùng sửa `HoiDapView.vue`) khi merge — đã resolve bằng merge `master` vào nhánh `feature/R-15` (giữ cả `useConversationHistory` của R-15 lẫn `SelectFiles` của R-14), verify lại `vue-tsc`/`vitest` sạch trước khi merge tiếp.

Tóm tắt:
- **R-14**: app tự đóng khi hủy hộp thoại chọn file đính kèm — chuyển hẳn từ `<input type="file">` HTML sang dialog chọn file native của Wails (`App.SelectFiles()` gọi `runtime.OpenMultipleFilesDialog`, theo https://wails.io/features/dialogs/file/). Không tái hiện được bug gốc trong môi trường cloud (Xvfb+fluxbox+webkit2gtk-4.1: hủy dialog không làm app đóng, cả trước và sau khi sửa) — vẫn áp dụng fix theo đúng hướng tiêu chí xong, khuyến nghị người dùng xác nhận lại trên máy thật. Phát hiện thêm: có thể test tương tác GUI thật (không chỉ ảnh tĩnh) qua Xvfb + fluxbox + xdotool/wmctrl.
- **R-15**: gom UI "Lịch sử hội thoại" + nút "Phiên hỏi đáp mới" từ `HoiDapView.vue` lên `AppShell.vue` (cấp menu chính), dùng composable singleton `useConversationHistory.ts` (dự án chưa có Pinia) + cơ chế "nonce" để đảm bảo `watch` luôn bắn đúng khi điều hướng từ màn khác.

Ghi nhận thêm (không sửa, ngoài phạm vi): test có sẵn `HoiDapView.spec.ts > "hiện panel Chỉ số nổi bật..."` vẫn fail từ trước, không liên quan R-14/R-15 (đã xác nhận lại bằng git stash ở từng agent, và lại một lần nữa khi resolve conflict).

Page đã cập nhật: `man-hinh-hoi-dap-cai-dat.md` (mục "Đã hoàn thành" — làn R nay xong hết 100%, R-01…R-15), `kien-truc-ky-thuat.md` (bổ sung R-14/R-15 + quy ước composable singleton dùng chung AppShell/view con), `lo-trinh-va-lan.md` (trạng thái tiến độ), `moi-truong-thi-cong.md` (bổ sung năng lực test tương tác GUI thật qua Xvfb+fluxbox+xdotool). Đã cập nhật `docs/lo-trinh.md`: đánh `✅ R-14`/`✅ R-15`, tick checklist mục 11, sync `wiki/raw/lo-trinh.md`. **Làn `R` nay đã hoàn tất toàn bộ (R-01…R-15).**

## [2026-12-29] ingest | W-01 — Checklist migration Wails v2 → v3

Nguồn: `.specify/specs/W-01/spec.md`, `plan.md`, `tasks.md`, `checklist-migration.md`. Hạng mục đầu tiên của lộ trình v2 (`docs/lo-trinh-v2.md`, làn `P`/`W`/`U`/`V`/`T` — bổ sung cho v1, không sửa `docs/lo-trinh.md`) được ingest vào wiki.

Guide chính thức `wails.io/migration/v2-to-v3/` trả HTTP 403 khi tải tự động (`WebFetch`/subagent đều gặp) — đọc được bản gốc tiếng Anh bằng cách clone shallow repo `wailsapp/wails` và đọc `docs/mpress/content/migration/v2-to-v3.md` (khớp slug `migration/v2-to-v3`, không phải bản dịch). Checklist liệt kê 25 điểm đã xác nhận (có nguồn guide hoặc code) và 7 điểm chưa xác nhận (cần tra API reference cụ thể khi thi công `W-02`/`W-03`): field `BackgroundColour` tương đương, API chọn nhiều file, API Save dialog, tên method Show/Hide/Unminimise trên window, cách test service không cần app thật, đường dẫn `bindings/...` cụ thể, lệnh cài CLI `wails3`.

Phát hiện quan trọng thay đổi quyết định cũ: Wails v3.0.0 đã **ổn định** (không còn alpha) cho Windows/macOS/Linux, và có **system tray built-in** (`app.SystemTray.New()`) — không cần thư viện ngoài `energye/systray` như `docs/lo-trinh-v2.md` dự tính ban đầu cho `T-01`.

Page đã cập nhật/tạo: `wails-v3-migration.md` (**mới** — bảng đối chiếu API v2→v3 đầy đủ, điểm đã/chưa xác nhận, trạng thái thi công làn `W`), `kien-truc-ky-thuat.md` (thay thế quyết định cũ "giữ nguyên Wails v2" bằng ghi chú trỏ sang `wails-v3-migration`), `index.md` (thêm mục Lộ trình v2 + page mới), `CLAUDE.md` (thêm `raw/lo-trinh-v2.md` vào danh sách nguồn). Copy `docs/lo-trinh-v2.md` → `raw/lo-trinh-v2.md`. Đã cập nhật `docs/lo-trinh-v2.md`: đánh `✅ W-01`, tick checklist mục 7.

## [2026-12-29] ingest | W-02 — Migrate app/core sang Wails v3 (code thật)
- Cập nhật `pages/wails-v3-migration.md`: xác nhận các điểm trước đây "chưa xác nhận" bằng code thật đã chạy được (BackgroundColour/RGBA, OpenFileWithOptions nhiều file, SaveFileWithOptions, test không cần app thật, đường dẫn binding, lệnh cài wails3, Show/Hide/UnMinimise/Quit), thêm mục "Môi trường: cần GTK3 + WebKit2GTK 4.1" và mục "Cấu trúc build v3" (scaffold `app/core/build/` + `Taskfile.yml`, lý do bỏ ios/android, redirect FE sang `app/ui`). Đánh dấu trạng thái thi công W-02 ✅.
- `docs/lo-trinh-v2.md` đã đánh `✅ W-02` và tick checklist mục 10.
- Nguồn: `.specify/specs/W-02/{spec,plan,tasks}.md`, `evidence/summary.md`.

## [2026-12-29] ingest | W-03 — Sinh lại binding FE cho Wails v3 (code thật)
- Cập nhật `pages/wails-v3-migration.md`: thêm mục "Binding FE v3 (app/ui/bindings/, W-03)" — đường dẫn import mới, khác biệt kiểu `T[] | null` cần `?? []`, đổi API event `EventsOn(name, cb)` → `Events.On(name, cb)` nhận `WailsEvent{data}`, cách mock test theo API mới. Đánh dấu trạng thái thi công W-03 ✅.
- `docs/lo-trinh-v2.md` đã đánh `✅ W-03` và tick checklist mục 10.
- Nguồn: `.specify/specs/W-03/{spec,plan,tasks}.md`, `evidence/summary.md`.

## [2026-12-29] ingest | W-04 — Cập nhật tài liệu sau migrate Wails v3
- `docs/cong-nghe.md` + `CLAUDE.md`: thay lệnh build/dev `wails`/`wails build`/`wails dev` v2 → `wails3 build -tags gtk3`/`xvfb-run wails3 dev`; gắn nhãn lịch sử rõ ràng cho các ghi chú N-01/X-03 cũ (Wails v2), thêm đoạn hiện trạng Wails v3 song song.
- `pages/kien-truc-ky-thuat.md`: sửa các đoạn mô tả kiến trúc Core↔UI còn nói Wails v2 là hiện trạng (mục "Tách biệt Core↔UI", "Hiện trạng sau N-01", mục binding `wailsjs` tay) — đổi khớp hiện trạng thật sau `W-02`/`W-03` (`RegisterService`, `app/ui/bindings/`, `@wailsio/runtime`), giữ nguyên đoạn lịch sử nhưng gắn nhãn rõ.
- `docs/lo-trinh-v2.md` đã đánh `✅ W-04` và tick checklist mục 10.
- Nguồn: `.specify/specs/W-04/{spec,plan,tasks}.md`, `evidence/summary.md`.

## [2026-12-29] ingest | U-01 — Nguồn phiên bản duy nhất (VERSION)
- Thêm `pages/kien-truc-ky-thuat.md` mục "Nguồn phiên bản duy nhất (VERSION, từ U-01)": file `VERSION` ở root, `scripts/version.sh`, cách inject qua ldflags (`-X main.version=...`), cờ `--version` in rồi thoát, ghi chú `build/config.yml` chưa đồng bộ (ngoài phạm vi U-01).
- `docs/lo-trinh-v2.md` đã đánh `✅ U-01` và tick checklist mục 10.
- Nguồn: `.specify/specs/U-01/{spec,plan,tasks}.md`, `evidence/summary.md`.

## [2026-12-29] ingest | U-02 — Workflow GitHub Actions build đa nền tảng
- Thêm `pages/kien-truc-ky-thuat.md` mục "Workflow build đa nền tảng (.github/workflows/release.yml, từ U-02)": trigger workflow_dispatch thủ công, input version tuỳ chọn (fallback scripts/version.sh), 3 job Linux/macOS/Windows, cách cài wails3 CLI trong CI, giới hạn chưa chạy thật trên GitHub (chỉ validate actionlint).
- `docs/lo-trinh-v2.md` đã đánh `✅ U-02` và tick checklist mục 10.
- Nguồn: `.specify/specs/U-02/{spec,plan,tasks}.md`, `evidence/summary.md`.

## [2026-12-29] ingest | U-03 — Job release tạo GitHub Release
- Thêm `pages/kien-truc-ky-thuat.md` mục "Job release tạo GitHub Release (từ U-03)": job `release` phụ thuộc 3 job build, download artifact, `gh release create --generate-notes`, không draft/prerelease, giới hạn chưa xử lý trùng tag.
- `docs/lo-trinh-v2.md` đã đánh `✅ U-03` và tick checklist mục 10.
- Nguồn: `.specify/specs/U-03/{spec,plan,tasks}.md`, `evidence/summary.md`.

## [2026-12-29] ingest | U-04 — Tích hợp updater chính thức (GitHub Releases)
- Thêm `pages/kien-truc-ky-thuat.md` mục "Tích hợp updater chính thức (app.Updater, từ U-04)": internal/update/Config trỏ GitHub provider headless, cách provider github tự so sánh semver, cách test với noopHost/noopWindow tự viết (không export sẵn từ framework), giới hạn chưa có UI/polling/ký số (U-05).
- `docs/lo-trinh-v2.md` đã đánh `✅ U-04` và tick checklist mục 10.
- Nguồn: `.specify/specs/U-04/{spec,plan,tasks}.md`, `evidence/summary.md`.

## [2026-12-29] ingest | U-05 — Ký bản phát hành (Ed25519)
- Thêm `pages/kien-truc-ky-thuat.md` mục "Ký release Ed25519 + xác thực trong updater (từ U-05)": CLI sign-release, WithSignature provider wrapper, quy ước ký digest SHA-256 (không ký raw file), tích hợp workflow release.yml, bước một-lần tạo secret.
- `docs/release.md` đã thêm mục "Bước một-lần: tạo khoá ký release" — sync `wiki/raw/lo-trinh-v2.md` (không có raw riêng cho release.md, chỉ lo-trinh-v2.md đổi trạng thái).
- `docs/lo-trinh-v2.md` đã đánh `✅ U-05` và tick checklist mục 10.
- Nguồn: `.specify/specs/U-05/{spec,plan,tasks}.md`, `evidence/summary.md`.

## [2026-12-29] ingest | U-06 — IPC CheckForUpdate + event UPDATE_AVAILABLE
- Thêm `pages/kien-truc-ky-thuat.md` mục "IPC CheckForUpdate() + event UPDATE_AVAILABLE (từ U-06)": quy ước tách hàm map thuần khỏi App để test không cần Updater thật, cách lấy DownloadURL, lưu ý flag `-d` khi chạy `wails3 generate bindings`.
- `docs/lo-trinh-v2.md` đã đánh `✅ U-06` và tick checklist mục 10.
- Nguồn: `.specify/specs/U-06/{spec,plan,tasks}.md`, `evidence/summary.md`.

## [2026-12-29] ingest | U-07 — Banner thông báo cập nhật (FE)
- Thêm `pages/kien-truc-ky-thuat.md` mục "Banner thông báo cập nhật (FE, từ U-07)": useAppUpdate singleton, cách wire vào AppShell, sora-update-banner tái dùng sora-button, quy ước mock test khi thêm singleton mới chạm AppShell.
- `docs/lo-trinh-v2.md` đã đánh `✅ U-07` và tick checklist mục 10.
- Nguồn: `.specify/specs/U-07/{spec,plan,tasks}.md`, `evidence/summary.md`.

## [2026-12-29] ingest | V-01 — Component sora-markdown-preview dùng chung
- Thêm `pages/kien-truc-ky-thuat.md` mục "Component sora-markdown-preview dùng chung (từ V-01)": tách renderMarkdown() của R-08 thành component riêng, chưa chạm HoiDapView.vue (đó là V-02).
- `docs/lo-trinh-v2.md` đã đánh `✅ V-01` và tick checklist mục 10.
- Nguồn: `.specify/specs/V-01/{spec,plan,tasks}.md`, `evidence/summary.md`.

## [2026-12-29] ingest | V-02 — Render markdown thật cho file đã chuyển đổi
- Thêm `pages/kien-truc-ky-thuat.md` mục "Khối markdown file đã chuyển đổi dùng sora-markdown-preview (từ V-02)": thay <pre> bằng component, bỏ white-space: pre-wrap, ghi chú nhánh assistant vẫn chưa hợp nhất.
- `docs/lo-trinh-v2.md` đã đánh `✅ V-02` và tick checklist mục 10.
- Nguồn: `.specify/specs/V-02/{spec,plan,tasks}.md`, `evidence/summary.md`.

## [2026-12-29] ingest | V-03 — Toggle preview/mã nguồn markdown
- Thêm `pages/kien-truc-ky-thuat.md` mục "Toggle preview/mã nguồn trên khối markdown file (từ V-03)": dùng sora-tabs, lưu ý state key theo index messages (không theo id vì id luôn 0).
- `docs/lo-trinh-v2.md` đã đánh `✅ V-03` và tick checklist mục 10.
- Nguồn: `.specify/specs/V-03/{spec,plan,tasks}.md`, `evidence/summary.md`.

## [2026-12-29] ingest | docs/lo-trinh-v2.md — thêm làn K (Crawl URL trong Hỏi đáp)
- Người dùng yêu cầu bổ sung tính năng "phát hiện URL trong câu hỏi → crawl nội dung trang web làm dữ liệu đầu vào" vào `docs/lo-trinh-v2.md`. Chia 6 hạng mục `K-01`..`K-06` (hợp đồng nhận diện URL → fetcher HTTP có chặn SSRF → extractor HTML→Markdown → cache `GetOrCrawl` → ghép vào `SendMessage` có bọc chống prompt-injection (tái dùng `A-07`) → FE hiện khối kết quả tái dùng `sora-markdown-preview`/`sora-tabs` của làn `V`). Thêm mục "7. Làn mới `K`" + checklist tương ứng, chưa thi công (chưa đánh `🚧`/`✅`).
- Cập nhật `wiki/index.md` (liệt kê 6 làn v2 thay vì 5).
- `wiki/raw/lo-trinh-v2.md` đồng bộ lại từ `docs/lo-trinh-v2.md`.

## [2026-12-29] ingest | K-01 — Nhận diện URL trong câu hỏi
- Thêm `pages/kien-truc-ky-thuat.md` mục "Package internal/webcrawl — nhận diện URL trong câu hỏi (từ K-01)": regex + quy tắc trim dấu câu bao quanh.
- `docs/lo-trinh-v2.md` đã đánh `✅ K-01` và tick checklist.
- Nguồn: `.specify/specs/K-01/{spec,plan,tasks}.md`, `evidence/summary.md`.

## [2026-12-29] ingest | K-02 — Fetcher HTTP chặn SSRF
- Thêm `pages/kien-truc-ky-thuat.md` mục "Fetcher HTTP chặn SSRF trong internal/webcrawl (từ K-02)": DialContext resolve+check IP trước khi dial, dial theo IP (chống rebinding), quy ước test dùng chính httptest.Server (loopback) để test SSRF guard.
- `docs/lo-trinh-v2.md` đã đánh `✅ K-02` và tick checklist.
- Nguồn: `.specify/specs/K-02/{spec,plan,tasks}.md`, `evidence/summary.md`.

## [2026-12-29] ingest | K-03 — Extractor HTML → Markdown
- Thêm `pages/kien-truc-ky-thuat.md` mục "Extractor HTML → Markdown trong internal/webcrawl (từ K-03)": ưu tiên main/article/fallback body, bỏ script/style/nav/footer, golang.org/x/net/html promote lên direct dep.
- `docs/lo-trinh-v2.md` đã đánh `✅ K-03` và tick checklist.
- Nguồn: `.specify/specs/K-03/{spec,plan,tasks}.md`, `evidence/summary.md`.

## [2026-12-29] ingest | K-04 — Cache crawl theo URL (TTL)
- Thêm `pages/kien-truc-ky-thuat.md` mục "Cache crawl theo URL + TTL trong internal/webcrawl (từ K-04)": tái dùng pattern GetOrConvert (D-04) + nowFunc test-swappable, fetched_at lưu RFC3339 tường minh.
- `docs/lo-trinh-v2.md` đã đánh `✅ K-04` và tick checklist.
- Nguồn: `.specify/specs/K-04/{spec,plan,tasks}.md`, `evidence/summary.md`.

## [2026-12-29] ingest | K-05 — Ghép crawl URL vào SendMessage
- Thêm `pages/kien-truc-ky-thuat.md` mục "Ghép crawl URL vào SendMessage (từ K-05)": nhánh song song fileContextMsgs, tái dùng BuildReferenceBlock (A-07) + GetOrCrawl (K-04), crawlURL package-level var test-swappable.
- `docs/lo-trinh-v2.md` đã đánh `✅ K-05` và tick checklist.
- Nguồn: `.specify/specs/K-05/{spec,plan,tasks}.md`, `evidence/summary.md`.

## [2026-12-29] ingest | K-06 — Hiện khối nội dung đã crawl
- Thêm `pages/kien-truc-ky-thuat.md` mục "Hiện khối nội dung đã crawl trong Hỏi đáp (từ K-06)": mở rộng ChatReply tối thiểu, tái dùng sora-tabs/sora-markdown-preview từ V-02/V-03.
- `docs/lo-trinh-v2.md` đã đánh `✅ K-06`, hoàn tất toàn bộ làn K. Tick checklist.
- Nguồn: `.specify/specs/K-06/{spec,plan,tasks}.md`, `evidence/summary.md`.

## [2026-12-29] ingest | T-01 — Icon khay hệ thống
- Thêm `pages/kien-truc-ky-thuat.md` mục "Icon khay hệ thống (system tray, từ T-01)": energye/systray callback-based, WireMenu tách test được qua 2 interface tối thiểu.
- `docs/lo-trinh-v2.md` đã đánh `✅ T-01`. Tick checklist.
- Nguồn: `.specify/specs/T-01/{spec,plan,tasks}.md`, `evidence/summary.md`.

## [2026-12-29] ingest | T-02 — Ẩn thay vì thoát khi đóng cửa sổ
- Thêm `pages/kien-truc-ky-thuat.md` mục "Ẩn thay vì thoát khi đóng cửa sổ (từ T-02)": HandleClosing tách test được, map API Wails v2→v3 (OnBeforeClose → OnWindowEvent).
- `docs/lo-trinh-v2.md` đã đánh `✅ T-02`. Tick checklist.
- Nguồn: `.specify/specs/T-02/{spec,plan,tasks}.md`, `evidence/summary.md`.

## [2026-12-29] ingest | V-04 — Nút tải file .md cho mọi khối markdown (bugfix)
- Thêm `pages/kien-truc-ky-thuat.md` mục "Nút tải file .md cho mọi khối markdown (từ V-04, bugfix)": BE `ExportMarkdownContent(content, defaultName)` (không cần fileID, khác `ExportMarkdownFile`/D-05); FE `looksLikeMarkdown()` + `downloadMarkdownContent()` trong `HoiDapView.vue`.
- Cập nhật `index.md` mục kiến trúc kỹ thuật, nhắc thêm V-01…V-04.
- `docs/lo-trinh-v2.md` đã đánh `✅ V-04`. Tick checklist.
- Nguồn: `.specify/specs/V-04/{spec,plan,tasks}.md`, `evidence/testcases.md`.

## [2026-12-29] ingest | V-05 — File chip gọn + panel bên phải cho markdown

- Thêm `pages/kien-truc-ky-thuat.md` mục "File chip gọn + panel bên phải cho nội dung markdown (từ V-05)": khối `m.markdownFile` trong bong bóng chat đổi từ hiện toàn bộ nội dung sang chỉ hiện 1 file chip bấm được; nội dung đầy đủ (preview + toggle mã nguồn) chuyển vào panel bên phải, dùng chung `<aside class="sora-hoi-dap__insight">` với panel "Chỉ số nổi bật" (mutual-exclusive qua `filePanelIndex`/`insightVisible`).
- Cập nhật `index.md` mục kiến trúc kỹ thuật, nhắc thêm V-05.
- `docs/lo-trinh-v2.md` đã đánh `✅ V-05`. Tick checklist.
- Nguồn: `.specify/specs/V-05/{spec,plan,tasks}.md`, `evidence/testcases.md`.

## [2026-12-29] fix | V-05 — bổ sung thiếu phạm vi AI tự sinh markdown (V-04)

- Phát hiện sau review user: `V-05` ban đầu chỉ xử lý khối `markdownFile` (D-05), bỏ sót câu trả lời AI tự sinh markdown không qua file (V-04) — đúng ra phải gồm cả hai theo mô tả hạng mục trong `docs/lo-trinh-v2.md`.
- Sửa `pages/kien-truc-ky-thuat.md` mục "File chip gọn + panel bên phải...": nêu rõ áp dụng cho cả `markdownFile` lẫn AI tự sinh (`filePanelTitle()`/`filePanelContent()` chọn nguồn theo message).
- Nguồn: `.specify/specs/V-05/evidence/testcases.md` (mục "Bổ sung sau review").

## [2026-12-29] fix | V-05 — hiện chip theo ý định câu hỏi, không theo cú pháp trả lời

- Phát hiện sau review user: hầu hết câu trả lời AI đều có chút cú pháp markdown (in đậm, danh sách...), dùng `looksLikeMarkdown(m.content)` khiến chip hiện tràn lan dù người dùng không yêu cầu file.
- Sửa: bỏ `looksLikeMarkdown`, thêm `wantsMarkdownFile(userContent)`/`precedingUserWantsMarkdownFile(i)` — chỉ hiện chip khi **câu hỏi liền trước** chứa `.md`/`markdown`.
- Cập nhật `pages/kien-truc-ky-thuat.md` mục "File chip gọn + panel bên phải...": thêm mục "Quy ước quan trọng (sửa sau review)".
- Nguồn: `.specify/specs/V-05/evidence/testcases.md`.

## [2026-12-29] ingest | V-06 — Chỉ báo file kết quả từ BE thay heuristic ở FE

- Thay cả 2 heuristic FE của `V-05` (`looksLikeMarkdown`, rồi `wantsMarkdownFile`/`precedingUserWantsMarkdownFile`) bằng chỉ báo tường minh từ chính AI: BE luôn chèn system message `fileMarkerInstruction` (độc lập `system_prompt` tuỳ chỉnh, S-06) hướng dẫn AI kết thúc câu trả lời bằng `<!--sora-file:ten-file.md-->` khi cố ý tạo file kết quả.
- `extractGeneratedFile(content)` (BE, `app.go`) tách chỉ báo khỏi nội dung trước khi lưu/trả về; hợp đồng IPC mới `GeneratedFile{Name}` trong `ChatReply` (`pkg/types/types.go` ↔ `shared/types.ts`).
- FE: `useChat.ts` gắn `generatedFile` vào `ChatMessage`; `HoiDapView.vue` xoá hẳn heuristic cũ, dùng `m.generatedFile` để quyết định hiện file chip/panel/tải file.
- Thêm `pages/kien-truc-ky-thuat.md` mục "Chỉ báo file kết quả từ BE thay heuristic đoán ý định ở FE (từ V-06)"; cập nhật "Lịch sử" trong mục V-05 trỏ sang đây; cập nhật `index.md`.
- `docs/lo-trinh-v2.md` đã đánh `✅ V-06`. Tick checklist.
- Nguồn: `.specify/specs/V-06/{spec,plan,tasks}.md`, `evidence/testcases.md`.

## [2026-12-29] ingest | L-01 — Log request/response gửi LLM

- Thêm `pages/kien-truc-ky-thuat.md` mục "Log request/response gửi LLM (từ L-01)": `internal/llm/logger.go` ghi JSON Lines vào `logs/llm.log`; `Chat`/`ChatStream` dùng named return + 1 `defer logExchange(...)` thay vì sửa từng điểm return — quy ước mới khi cần log/cleanup bất kể nhánh return.
- Cập nhật `index.md` mục kiến trúc kỹ thuật, nhắc thêm L-01.
- `docs/lo-trinh-v2.md` đã đánh `✅ L-01`. Tick checklist.
- Nguồn: `.specify/specs/L-01/{spec,plan,tasks}.md`, `evidence/testcases.md`.

## [2026-12-29] ingest | V2-01 — Type MessageBlock + parse/serialize content

- Thêm `pages/kien-truc-ky-thuat.md` mục "Content message có cấu trúc — MessageBlock (từ V2-01, làn V2)": `internal/history/content.go` — `ParseMessageContent` đọc được cả JSON block mới lẫn 2 định dạng cũ (plain text, chỉ báo V-06), `SerializeMessageContent` roundtrip đúng; lưu ý `internal/history` không import được `package main` nên khai lại 1 regex nhỏ thay vì tái cấu trúc app.go.
- Cập nhật `index.md` mục kiến trúc kỹ thuật, nhắc thêm V2-01.
- `docs/lo-trinh-v2.md` đã đánh `✅ V2-01`. Tick checklist.
- Nguồn: `.specify/specs/V2-01/{spec,plan,tasks}.md`, `evidence/testcases.md`.

## [2026-12-29] ingest | V2-02 — LLM trả JSON block thay marker text

- Cập nhật `pages/kien-truc-ky-thuat.md` mục V2: `MessageBlock` chuyển từ `internal/history` sang `pkg/types` (đi qua IPC); `fileMarkerInstruction` đổi sang yêu cầu JSON mảng block; xoá `fileMarkerRe`/`extractGeneratedFile`, dùng `history.ParseMessageContent`/`SerializeMessageContent` làm nguồn đọc/ghi duy nhất ở cả `SendMessage` và `GetConversation`; DB giờ luôn lưu content dạng JSON block.
- Cập nhật `index.md` mục kiến trúc kỹ thuật.
- `docs/lo-trinh-v2.md` đánh `✅ V2-02`.
- Nguồn: `.specify/specs/V2-02/{spec,plan,tasks}.md`, `evidence/testcases.md`.

## [2026-12-29] ingest | V2-03 — FE render bong bóng chat theo blocks

- Cập nhật `pages/kien-truc-ky-thuat.md` mục V2: `useChat.ts` thêm `ChatMessage.blocks`; `HoiDapView.vue` helper `messageBlocks()` lặp qua block render chip/markdown, `filePanelIndex` tách cặp `(index, blockIndex)`; xoá `stripChatPreamble`/`HR_LINE_RE` (hack cũ V-04).
- Cập nhật `index.md` — hoàn tất làn V2 giai đoạn 1 (V2-01/V2-02/V2-03).
- `docs/lo-trinh-v2.md` đánh `✅ V2-03`.
- Nguồn: `.specify/specs/V2-03/{spec,plan,tasks}.md`, `evidence/testcases.md`.
## [2026-12-29] ingest | V-07: Resize width panel xem file

- Panel bên phải (`sora-hoi-dap__insight`, V-05) từ width cố định 300px đổi thành co giãn 240-640px bằng kéo handle cạnh trái; state chỉ sống trong phiên (ref component, không persist).
- `docs/lo-trinh-v2.md` đánh `✅ V-07`.
- Nguồn: `.specify/specs/V-07/{spec,plan,tasks}.md`, `evidence/testcases.md`.

## [2026-12-29] ingest | H-01: Fix tiêu đề hội thoại vỡ UTF-8

- `SaveMessage` (app.go) sinh title: trim khoảng trắng + cắt theo rune thay byte, tránh vỡ ký tự tiếng Việt có dấu.
- `docs/lo-trinh-v2.md` đánh `✅ H-01`.
- Nguồn: `.specify/specs/H-01/{spec,plan,tasks}.md`, `evidence/testcases.md`.

## [2026-12-29] ingest | H-02: Tiêu đề khung chat hết hard-code

- `HoiDapView.vue` thêm `conversationTitle` computed từ `historyItems` (useConversationHistory), thay chữ cứng "Tóm tắt báo cáo Q4".
- `docs/lo-trinh-v2.md` đánh `✅ H-02`.
- Nguồn: `.specify/specs/H-02/{spec,plan,tasks}.md`, `evidence/testcases.md`.

## [2026-12-30] ingest | G-01: Gộp "File trong phiên này" vào sidebar chung

- `AppShell.vue` thêm khối "File trong phiên này" (gọi riêng `useSessionFiles()`, chỉ hiện ở route `/hoi-dap`), dưới "Lịch sử hội thoại"; `HoiDapView.vue` bỏ hẳn `<aside class="sora-hoi-dap__sidebar">` (cột thứ 3) — màn Hỏi đáp còn đúng 2 cột, khớp prototype.
- Cập nhật `[[lo-trinh-va-lan]]` (thêm mục "Lộ trình v2" — lần ingest đầu tiên cho `lo-trinh-v2.md` vào page vận hành, trước đó chỉ nhắc ở `index.md`) và `[[man-hinh-hoi-dap-cai-dat]]` (sửa mô tả M-01 đã lỗi thời, nối R-15 → G-01).
- `docs/lo-trinh-v2.md` đánh `✅ G-01`.
- Nguồn: `.specify/specs/G-01/{spec,plan,tasks}.md`, `evidence/testcases.md`, `evidence/result.png`.

## [2026-12-30] ingest | G-02: Ẩn "Lịch sử hội thoại" ở các màn khác Hỏi đáp

- `AppShell.vue` bọc khối "Lịch sử hội thoại" trong `v-if="isHoiDap"` (tái dùng computed từ G-01), chỉ hiện ở `/hoi-dap`.
- Viết lại 2 bài test `R-15` cũ ở `AppShell.spec.ts` khẳng định hành vi ngược (hiện/bấm được từ Cài đặt) — thay đổi hành vi có chủ đích, không phải hồi quy.
- Cập nhật `[[lo-trinh-va-lan]]` (mục "Lộ trình v2" + mục riêng `G-02`) và `[[man-hinh-hoi-dap-cai-dat]]` (ghi chú R-15 mục mô tả hành vi cũ đã bị thay thế).
- `docs/lo-trinh-v2.md` đánh `✅ G-02`.
- Nguồn: `.specify/specs/G-02/{spec,plan,tasks}.md`, `evidence/testcases.md`, `evidence/result.png`.

## [2026-12-30] ingest | G-03: Soát layout CaiDatView khớp Settings.dc.html, khép làn G
- Bố cục (1 cột, `max-width: 900px`, padding, card "Kết nối đã lưu") đã đúng prototype từ trước, không cần sửa.
- Lỗi thực tế phát hiện: `.sora-view--cai-dat` thiếu `min-height: 0`/`overflow-y: auto` trong khi `.sora-app-shell__content` (cha) đã khoá `overflow: hidden` (R-10) — nội dung dài bị cắt mất, không cuộn được trên màn hình thấp. Đo bằng `agent-browser eval` đọc `scrollHeight`/`clientHeight` thật, không chỉ nhìn ảnh.
- Sửa: thêm `min-height: 0; overflow-y: auto;` vào `.sora-view--cai-dat`. Test mới: `CaiDatView.layout.spec.ts`.
- Cập nhật `[[lo-trinh-va-lan]]` (mục riêng `G-03`, chốt làn `G` ✅ toàn bộ) và `[[man-hinh-hoi-dap-cai-dat]]` (ghi chú lưu ý khi soát layout tương lai).
- `docs/lo-trinh-v2.md` đánh `✅ G-03`.
- Nguồn: `.specify/specs/G-03/{spec,plan,tasks}.md`, `evidence/testcases.md`, `evidence/{before,result}.png`.

## [2026-12-30] ingest | PG-01: BE phân trang GetConversation
- Đổi hẳn `Repository.GetConversation`/`App.GetConversation` sang nhận `beforeMessageID, limit`, thêm `HasMore` vào `ConversationDetail`.
- Quyết định quan trọng: `limit` mang 2 nghĩa khác nhau theo lớp gọi — repository (`0`=không giới hạn) vs App/IPC (`0`→ép 20) — để call site nội bộ ở `SendMessage` tiếp tục nhận toàn bộ lịch sử cho model, tránh hồi quy.
- `useChat.ts` gọi `GetConversation(id, 0, 0)` để khớp chữ ký mới, chưa có UX tải thêm (PG-02).
- `go test ./internal/history/...` + `vitest run`/`vue-tsc`/`eslint` qua. `go test`/`go build` gốc (`sora-agent-studio/core`) vẫn không chạy được trong môi trường này do thiếu header dev gtk3/webkit2gtk (hạn chế có từ trước, không liên quan PG-01).
- Cập nhật `[[lo-trinh-va-lan]]` (mục riêng `PG-01`) và `[[kien-truc-ky-thuat]]` (mục riêng, lưu ý 2 tầng ý nghĩa `limit`) và `[[man-hinh-hoi-dap-cai-dat]]`.
- `docs/lo-trinh-v2.md` đánh `✅ PG-01`.
- Nguồn: `.specify/specs/PG-01/{spec,plan,tasks}.md`, `evidence/testcases.md`.

## [2026-12-30] ingest | PG-02: FE loading + tự động tải thêm khi cuộn, khép làn PG
- `useChat.ts` thêm `hasMore`/`loadingConversation`/`loadingMore` + `loadMoreHistory()` (gọi GetConversation với beforeMessageID=tin cũ nhất, nối đầu danh sách, tự chặn gọi chồng).
- `HoiDapView.vue` dùng `SoraSpinner` (lần đầu dùng thật, trước chỉ có trong Component Library) cho cả 2 trạng thái tải; `@scroll` trên chatRef kích hoạt tải thêm khi gần đầu khung chat; giữ vị trí cuộn bằng công thức scrollTop += (scrollHeightAfter - scrollHeightBefore).
- Không xung đột với watch tự-cuộn-xuống-đáy của R-12 vì điều kiện isNearBottom tự nhiên sai khi đang ở đầu khung chat — không cần cờ loại trừ thêm.
- vitest 166/166 (7 test mới) + vue-tsc/eslint qua. Không xác nhận trực quan loading/tải-thêm bằng agent-browser được (không có BE thật độc lập trong môi trường cloud) — xác nhận qua test tự động với promise trì hoãn.
- Cập nhật `[[lo-trinh-va-lan]]` (mục riêng `PG-02`, chốt làn `PG` ✅ toàn bộ) và `[[man-hinh-hoi-dap-cai-dat]]`.
- `docs/lo-trinh-v2.md` đánh `✅ PG-02`.
- Nguồn: `.specify/specs/PG-02/{spec,plan,tasks}.md`, `evidence/testcases.md`.

## [2026-12-30] ingest | RM-01: Gỡ bỏ toàn bộ tính năng Chỉ số nổi bật
- Xóa BE: `AnalyzeHighlights` (`app.go`), `internal/analysis/highlight.go` + test, type `HighlightCard`/`HighlightResult`.
- Xóa FE: `useHighlights.ts`/`.spec.ts`, `useInsightPanel.ts`, mirror type `shared/types.ts`.
- `HoiDapView.vue`: panel bên phải (`aside.sora-hoi-dap__insight`, V-05/V-07) trước dùng chung 2 chế độ (xem file / chỉ số nổi bật) qua `v-if="insightVisible || filePanelIndex !== null"`, nay rút gọn còn đúng 1 nhánh `v-if="filePanelIndex !== null"` (chỉ xem file); xóa nút header + nút "Xem chỉ số nổi bật →"; xóa CSS orphan liên quan.
- Test resize panel (V-07) trong `HoiDapView.spec.ts` đổi cách mở panel sang qua file chip (nút toggle highlight đã gỡ) — hành vi resize không đổi; xóa 3 test riêng của tính năng highlight.
- `go build`/`go test` (trừ main package — giới hạn GTK3 đã biết) qua; `vitest run` 161/161, `vue-tsc`/`eslint` sạch.
- **Mâu thuẫn đã đánh dấu**: các trang wiki cũ mô tả A-06/M-04 như tính năng đang hoạt động (`nghiep-vu-cot-loi.md`, `kien-truc-ky-thuat.md`, `man-hinh-hoi-dap-cai-dat.md`, `lo-trinh-va-lan.md`) — đã sửa thành "ĐÃ GỠ BỎ ở RM-01", giữ đoạn lịch sử ở dạng ghi chú `>` để không mất ngữ cảnh quyết định cũ. `wails-v3-migration.md` và `prototype-ui.md` là ghi chép tại thời điểm migration/prototype cũ, không sửa (đúng lịch sử lúc đó).
- Khép làn `RM` (chỉ có RM-01) — ✅ toàn bộ.
- `docs/lo-trinh-v2.md` đánh `✅ RM-01`.
- Nguồn: `.specify/specs/RM-01/{spec,plan,tasks}.md`, `evidence/testcases.md`.

## [2026-12-30] ingest | T-03: Khôi phục cửa sổ từ tray (double-click icon)
- Thêm `WireDoubleClick(ctrl WindowController) func(systray.IMenu)` trong `internal/tray/tray.go` — closure gọi `ctrl.Show()`, cùng pattern `WireMenu` (T-01); `Run` gọi `systray.SetOnDClick(WireDoubleClick(ctrl))`.
- Không đổi `WindowController` interface, không đụng `main.go`.
- Test `TestWireDoubleClick_GoiDungHamKhoiPhuc` (mock, giống pattern test menu "Hiện ứng dụng" đã có).
- `go build`/`go test ./internal/...` qua toàn bộ, không hồi quy gói khác.
- Cập nhật `[[lo-trinh-va-lan]]` (làn `T` 2/7 → 3/7) và `[[kien-truc-ky-thuat]]` (mục mới nối tiếp `T-01`/`T-02`).
- `docs/lo-trinh-v2.md` đánh `✅ T-03`.
- Nguồn: `.specify/specs/T-03/{spec,plan,tasks}.md`, `evidence/testcases.md`.

## [2026-12-30] ingest | T-04: Theo dõi trạng thái ẩn/hiện cửa sổ + tín hiệu nội bộ khi trả lời xong lúc ẩn
- `App` thêm `windowHidden atomic.Bool`, `replyNotifier ReplyNotifier`, `SetWindowHidden`, `SetReplyNotifier`, `previewText`, `notifyIfHidden` (`app/core/app.go`); `SendMessage` gọi `notifyIfHidden` trước `emitChatStreamDone`.
- `main.go`: giữ biến `coreApp`, nối `SetWindowHidden(false)` vào `appWindowController.Show()` và `SetWindowHidden(true)` vào hide callback của `tray.HandleClosing`.
- Dùng callback Go thuần (không qua `a.app.Event.Emit`/IPC) — `T-05` chỉ cần `SetReplyNotifier` để nối OS notification thật.
- Cập nhật `[[lo-trinh-va-lan]]` (làn `T` 3/7 → 4/7), `[[kien-truc-ky-thuat]]` (mục mới), `[[moi-truong-thi-cong]]` (gói GTK3 dev nay cài được qua apt-get trong phiên này, khác các lần thử trước).
- Phát hiện + sửa bug tồn đọng từ `PG-01`: `app_test.go` gọi `GetConversation` thiếu tham số — lộ ra lần đầu vì `package main` build/test được (trước đó không bao giờ chạy được do thiếu GTK3 dev packages).
- Nguồn: `.specify/specs/T-04/{spec,plan,tasks}.md`, `evidence/testcases.md`.

## [2026-12-30] ingest | T-05: Gửi OS notification khi trả lời xong lúc cửa sổ ẩn
- Gói mới `internal/notify`: `Send` gọi `github.com/gen2brain/beeep` (best-effort), `OnClick` logic thuần (pattern `tray.WireMenu`) có unit test.
- `main.go` nối `coreApp.SetReplyNotifier` (hạ tầng `T-04`) → `notify.Send`.
- Hợp đồng mới `events.FocusConversation`/`FOCUS_CONVERSATION` + `FocusConversationEvent` (BE+FE) cho `T-06`.
- **Giới hạn chưa làm**: `OnClick` chưa nối với click thật trên OS notification (beeep không có API đó, cần D-Bus action/Toast Activation/NSUserNotificationCenter theo từng OS + desktop thật để verify) — để lại khi có máy thật, cùng giới hạn `X-03`. `FocusConversation` vì vậy mới chỉ là hợp đồng, chưa có nơi phát thật.
- Cập nhật `[[lo-trinh-va-lan]]` (làn `T` 4/7 → 5/7, có ghi chú giới hạn), `[[kien-truc-ky-thuat]]` (mục mới).
- Nguồn: `.specify/specs/T-05/{spec,plan,tasks}.md`, `evidence/testcases.md`.

## [2026-12-30] ingest | T-06: FE tự focus đúng hội thoại khi nhận FOCUS_CONVERSATION
- Composable mới `useFocusConversation` (`app/ui/src/composables/`): lắng nghe `FOCUS_CONVERSATION`, gọi `openFromHistory` (tái dùng cơ chế `pendingNonce` từ `R-15`), điều hướng `/hoi-dap` nếu cần.
- Gọi `useFocusConversation()` trong `AppShell.vue` (mounted toàn cục, giống `useConversationHistory`/`useAppUpdate`).
- Test: `useFocusConversation.spec.ts` (đơn vị) + 1 test tích hợp mới trong `AppShell.spec.ts` (mount AppShell+HoiDapView qua router thật, emit event → đúng route + đúng `GetConversation`).
- Cập nhật `[[lo-trinh-va-lan]]` (làn `T` 5/7 → 6/7), `[[kien-truc-ky-thuat]]` (mục mới, nối tiếp mục `T-05`).
- Ghi chú: composable đã sẵn sàng, tự chạy đúng khi `T-05` nối xong click thật trên OS notification (hiện `FOCUS_CONVERSATION` chưa có nơi phát thật ngoài test, như đã ghi ở `T-05`).
- Nguồn: `.specify/specs/T-06/{spec,plan,tasks}.md`, `evidence/testcases.md`.

## [2026-12-30] ingest | T-07 — Tuỳ chọn bật/tắt thông báo khi có câu trả lời mới (khép làn T)
- `notifyIfHidden` (`app.go`) kiểm thêm `a.settings.Get("notifications_enabled") == "false"` để bỏ qua gửi notification — không IPC mới, tái dùng `GetSetting`/`SaveSetting` chung từ `S-06`. Mặc định bật khi chưa cấu hình.
- FE: `useNotificationSettings.ts` (giống `usePromptSettings`) + checkbox trong tab Prompt & Instruction của `CaiDatView.vue`, tự lưu khi đổi.
- Phát hiện khi chạy full `vitest`: `AppShell.spec.ts` mount `CaiDatView` qua route nhưng thiếu mock `GetSetting`/`SaveSetting` → unhandled rejection; đã thêm 2 mock đó.
- Cập nhật `[[lo-trinh-va-lan]]` (làn `T` 6/7 → **✅ toàn bộ 7/7**), `[[kien-truc-ky-thuat]]` (mục mới nối tiếp `T-06`), `index.md`.
- Ghi chú: giới hạn click thật trên OS notification ở `T-05` vẫn còn nguyên dù làn `T` đã xong — là giới hạn môi trường đã chấp nhận, không phải việc `T-07` còn thiếu.
- Nguồn: `.specify/specs/T-07/{spec,plan,tasks}.md`, `evidence/testcases.md`.

## [2026-12-30] ingest | K-07 — Set User-Agent giống trình duyệt thật cho crawl URL
- Nguyên nhân bug thực tế "crawl không hoạt động" người dùng báo: `fetch.go` không set `User-Agent`, Go mặc định gửi `Go-http-client/1.1` → nhiều site (xác nhận với Wikipedia) chặn thẳng `403`. Thêm `User-Agent`/`Accept`/`Accept-Language` giống trình duyệt thật vào request.
- Xác nhận fix bằng crawl thử thật: trước `403`/126 byte, sau `200`/trích được 59KB markdown.
- Research cách ChatGPT browsing/Perplexity xử lý fetch 1 trang do người dùng dán link — ghi vào `[[kien-truc-ky-thuat]]`, đồng thời thêm làn `LG` (Logo & mô tả ứng dụng) và `K-08`/`K-09` (ngưỡng nội dung quá ngắn cho SPA, nâng cấp extractor kiểu Readability) vào lộ trình trong phiên này.
- Cập nhật `[[kien-truc-ky-thuat]]` (mục mới nối tiếp `K-02`), `index.md`. Không cần mục mới trong `[[lo-trinh-va-lan]]` (chưa đổi tổng trạng thái làn, chỉ 1 hạng mục con).
- Nguồn: `.specify/specs/K-07/{spec,plan,tasks}.md`, `evidence/testcases.md`.

## [2026-12-30] ingest | K-08 — Báo lỗi rõ ràng khi crawl trang không đủ nội dung (SPA)
- Tách phần trích + kiểm ngưỡng của `crawlURL` ra hàm riêng `extractCrawledMarkdown` trong `app.go` (test được bằng HTML mẫu, không cần network). Ngưỡng `minCrawledContentLen = 200` ký tự.
- Nếu Markdown trích được dưới ngưỡng (trang SPA, HTML thô gần rỗng) → trả lỗi rõ ràng thay vì coi là thành công — tự động không bị cache (K-04) và tự động hiển thị cho người dùng (K-05), không cần sửa gì ở 2 chỗ đó.
- Cập nhật `[[kien-truc-ky-thuat]]` (mục mới trước `K-06`), `index.md`.
- Nguồn: `.specify/specs/K-08/{spec,plan,tasks}.md`, `evidence/testcases.md`.

## [2026-12-30] ingest | K-09 — Nâng cấp trích nội dung chính theo thuật toán kiểu Readability
- Khép toàn bộ làn K (K-01→K-09). Thay cách chọn vùng nội dung chính từ "tìm cứng main→article→body" sang heuristic chấm điểm kiểu Readability: `pickContentRoot`/`collectCandidates`/`contentScoreText` trong `internal/webcrawl/extract.go`, điểm = textLen(p/li/h1-6) - 2*linkLen(a) — sidebar dạng danh sách link luôn điểm âm.
- Toàn bộ test cũ của K-03 vẫn pass; thêm test mới xác nhận không bị sidebar (tag article, toàn link) đánh lừa.
- Cập nhật `[[kien-truc-ky-thuat]]` (mục K-03 mở rộng thêm phần K-09), `index.md` (làn K ✅ toàn bộ).
- Nguồn: `.specify/specs/K-09/{spec,plan,tasks}.md`, `evidence/testcases.md`.

## [2026-12-30] ingest | K3-01 — Xác nhận ExtractURL đúng với URL giữa câu, không phải nguyên nhân bug crawl
- Bug report người dùng (ảnh chụp UI + trace `logs/llm.log`): hỏi URL w3schools qua câu tiếng Việt, model trả lời như chưa crawl được. Thêm hạng mục mới lane `K3` (sửa lỗi crawl & parse) vào `docs/lo-trinh-v2.md`, gồm K3-01→K3-05.
- K3-01: viết test tái hiện đúng nguyên văn câu hỏi lỗi + case biên (query string trước dấu `?` kết câu, email không nhận nhầm) trong `internal/webcrawl/detect_test.go` — toàn bộ pass, không sửa `detect.go`.
- Kết luận: `ExtractURL` không phải nguyên nhân; hướng điều tra chuyển sang K3-02 (fetch/extract thật của w3schools) và K3-03 (SendMessage có thể đang nuốt lỗi crawl im lặng).
- Cập nhật `[[kien-truc-ky-thuat]]` (mục mới trước `K-08`), `index.md`.
- Nguồn: `.specify/specs/K3-01/{spec,plan,tasks}.md`, `evidence/{ket-luan.md,testcases.md}`.

## [2026-12-30] ingest | K3-02 — Tìm root cause thật bug crawl w3schools, sửa công thức điểm pickContentRoot
- Fetch thật w3schools.com/html/ xác nhận HTTP 200, vượt ngưỡng K-08, nhưng `pickContentRoot` (K-09) chọn nhầm khối quảng cáo "Tạo tài khoản" thay vì nội dung bài học thật — do công thức `score = textLen - 2*linkLen` phạt quá nặng các trang tutorial/doc có nhiều link chéo hợp lệ trong nội dung chính.
- Sửa `internal/webcrawl/extract.go`: đổi công thức sang `textLen - linkLen` (1x) + bỏ `"body"` khỏi `candidateTags` (phát sinh khi chạy test: body — superset mọi candidate — dễ thắng candidate con chỉ vì cộng dồn thêm nội dung không liên quan khi hệ số phạt nhẹ hơn).
- Thêm test `TestExtractMarkdown_NoiDungThatNhieuLinkCheo` tái hiện đúng tình huống lỗi; `TestExtractMarkdown_KhongBiSidebarDanhLua` (K-09 cũ) vẫn pass — không hồi quy. Xác nhận lại bằng fetch thật sau khi sửa: nội dung đúng là bài học HTML.
- Cập nhật `[[kien-truc-ky-thuat]]` (sửa đoạn K-09 cho khớp công thức mới + thêm mục root cause/fix K3-02), `index.md`.
- Nguồn: `.specify/specs/K3-02/{spec,plan,tasks}.md`, `evidence/{dieu-tra,xac-nhan-sau-sua,testcases}.md`.

## [2026-12-30] ingest | K3-03 — Xác nhận lỗi crawl không bị im lặng, giả thuyết ban đầu của K3 sai
- Giả thuyết ban đầu của lane K3 ("SendMessage để lỗi crawl lọt qua im lặng") kiểm chứng SAI — K3-02 đã cho thấy nguyên nhân thật là chọn sai nội dung (crawl không lỗi), không phải lỗi bị nuốt.
- Xác nhận bằng test, không sửa code chính: BE (K-05) đã trả lỗi ngay khi crawl lỗi, không gọi LLM — thêm test mới cho tổ hợp URL lỗi + file đính kèm (`TestSendMessageWithURLLoiVaFile_KhongAmThamBoQua`, trước đây chưa có coverage). FE (X-02) đã hiện đúng message lỗi thật qua `sora-chat-error-card`, không phải message mặc định — thêm test `useChat.spec.ts` xác nhận.
- Khuyến nghị cho K3-05: xác nhận trước khi viết code mới, rất có thể FE đã đáp ứng đúng từ trước.
- Cập nhật `[[kien-truc-ky-thuat]]` (mục mới sau `K3-02`), `index.md`.
- Nguồn: `.specify/specs/K3-03/{spec,plan,tasks}.md`, `evidence/{ket-luan,xac-nhan-fe,testcases}.md`.

## [2026-12-30] ingest | K3-04 — Sửa lỗi hiện JSON thô, unwrap JSON lồng 2 lớp
- Root cause: model yếu (vd gemma qua LM Studio) đôi khi tự lồng 2 lớp JSON — lớp ngoài hợp lệ (1 block text) nhưng Content của nó lại là 1 khối fenced JSON mảng block khác. ParseMessageContent (V2-02) trước đây chỉ unwrap đúng 1 lớp nên hiện nguyên văn JSON/fence lồng ra UI — đúng như ảnh chụp trong bug report gốc.
- Fix trong internal/history/content.go: tách helper tryParseBlocks (logic parse 1 lớp cũ) + isRealBlock (chặn JSON hợp lệ nhưng sai cấu trúc MessageBlock, vd [1,2,3]), thêm vòng lặp unwrap tối đa maxUnwrapDepth=3 — chỉ tiếp tục khi kết quả hiện tại là đúng 1 block text (nhiều block → dừng, tránh phá nội dung thật).
- Thêm 3 test: tái hiện đúng bug thật (JSON lồng 2 lớp theo log — red trước khi sửa, green sau), nhiều block lớp ngoài không unwrap nhầm, JSON hỏng/sai cấu trúc không bị phá. Toàn bộ test cũ (V2-01/V2-02) vẫn pass, go test ./... toàn bộ pass.
- Đây là hạng mục xử lý xong lỗi UI thứ 2 trong bug report gốc (lỗi 1 — w3schools không crawl được — đã xử lý K3-01/K3-02/K3-03). Chỉ còn K3-05.
- Cập nhật `[[kien-truc-ky-thuat]]` (mục mới ngay sau `V2-02`), `index.md`.
- Nguồn: `.specify/specs/K3-04/{spec,plan,tasks}.md`, `evidence/testcases.md`.

## [2026-12-30] ingest | K3-05 — Xác nhận FE hiện banner lỗi crawl (lane K3 hoàn tất)
- Theo khuyến nghị K3-03: xác nhận lại (không viết UI mới) FE đã hiện banner lỗi crawl đúng từ trước. Đọc HoiDapView.vue/useChat.ts: khi SendMessage lỗi, placeholder bong bóng trả lời bị xoá (messages.value.splice), không hiện bong bóng trả lời giả; error/errorKind set đúng để sora-chat-error-card (render tách biệt khỏi danh sách messages) hiện đúng message thật.
- Thêm 1 test trong useChat.spec.ts xác nhận messages chỉ còn đúng 1 message role user sau lỗi crawl. Không sửa code sản phẩm. 21/21 test pass.
- Lane K3 hoàn tất 5/5 (K3-01, K3-03, K3-05: xác nhận giả thuyết sai + bổ sung test; K3-02, K3-04: fix code thật). Cả 2 lỗi UI trong bug report gốc (w3schools không crawl được, hiện JSON thô) đã xử lý xong.
- Cập nhật `[[kien-truc-ky-thuat]]` (nối tiếp đoạn K3-03), `index.md`.
- Nguồn: `.specify/specs/K3-05/{spec,plan,tasks}.md`, `evidence/testcases.md`.
