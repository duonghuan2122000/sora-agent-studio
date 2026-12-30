---
title: Kiến trúc & quy ước kỹ thuật
date: 2026-12-30
tags: [kien-truc, wails, quy-uoc]
sources: [cong-nghe.md]
---

# Kiến trúc & quy ước kỹ thuật

Nền tảng app: **Wails (Go + Vue)** — Go biên dịch thành binary native, Vue chạy trong webview hệ điều hành (không bundle Chromium như Electron). Go đảm nhiệm toàn bộ **core logic** (đọc/convert file, xử lý LLM, DB, business rule); Vue đảm nhiệm toàn bộ **UI**.

Mục tiêu sản phẩm là Windows/macOS/Linux, nhưng môi trường thi công/test (cloud) chỉ có Linux — xem [[moi-truong-thi-cong]].

## Tách biệt Core (Go) ↔ UI (Vue) qua method binding của Wails

Nguyên tắc bắt buộc: **UI không chứa business logic**, Core không biết cách dữ liệu được hiển thị.

> **Đính chính thuật ngữ (2026-12-28, lịch sử)**: trước đây gọi cơ chế này là "IPC chuẩn" — dễ hiểu nhầm là một lớp IPC/RPC tự viết thêm. Thực tế project **không tự tạo lớp IPC nào**: toàn bộ giao tiếp Core↔UI dùng đúng cơ chế method binding gốc của Wails, bind trực tiếp method trên struct `App` (`app/core/app.go`, theo pattern `Greet` có sẵn từ scaffold). "IPC" vẫn dùng rải rác trong tài liệu/lộ trình như cách gọi tắt quen thuộc cho "method bind qua Wails", không phải tên một cơ chế riêng.
>
> **Cập nhật quyết định (2026-12-29, làn `W` trong `docs/lo-trinh-v2.md`) — đã hoàn tất, là hiện trạng**: quyết định "giữ nguyên Wails v2" ở trên **đã bị thay thế bằng Wails v3**. Lý do đổi: package updater chính thức (`wails.io/guides/updater/`, dùng ở làn `U` — Update App) chỉ tồn tại ở Wails v3 (`github.com/wailsapp/wails/v3/pkg/updater`), và bản thân Wails v3.0.0 đã **ổn định** (không còn alpha) cho Windows/macOS/Linux, có thêm system tray built-in sẵn (không cần thư viện ngoài như dự tính ban đầu cho làn `T`). `W-01`→`W-03` đã migrate xong: `app/core` dùng API v3 (`application.New`/`RegisterService`), `app/ui` dùng binding sinh bởi `wails3 generate bindings` (`app/ui/bindings/`) + `@wailsio/runtime`. Chi tiết điểm khác biệt API xem [[wails-v3-migration]].
- Core expose **bounded methods** trực tiếp trên struct `App`, đăng ký làm service qua binding của Wails v3 (`RegisterService`) — đây là hợp đồng giao tiếp chuẩn, không phải một lớp IPC tự viết. UI gọi như hàm async bình thường, không chạm trực tiếp DB/filesystem/LLM API.
- Kiểu dữ liệu qua IPC phải có struct Go rõ ràng + type TypeScript tương ứng (sinh bởi `wails3 generate bindings` vào `app/ui/bindings/sora-agent-studio/core/pkg/types/models.ts`).
- Event bất đồng bộ Core → UI (tiến trình convert, streaming câu trả lời...) dùng **event emit/listen** của Wails (`app.Event.Emit` ở Go, `Events.On` của `@wailsio/runtime` ở Vue), không polling.
- **Không hard-code tên event dạng chuỗi.** Định nghĩa tập trung:
  - Go: `app/core/pkg/events/events.go`
  - TypeScript: `app/ui/src/shared/events.ts`
  - Mọi nơi emit/listen phải import hằng số từ 2 file này, không viết literal string.

## Const/enum/type/struct dùng chung

Tập trung vào một file mỗi phía, không định nghĩa lặp một khái niệm dùng ≥2 nơi:

- Go: `app/core/pkg/types/types.go` (struct request/response IPC, enum trạng thái, const nghiệp vụ dùng chung).
- TypeScript: `app/ui/src/shared/types.ts` (type/interface tương ứng 1-1 với struct Go).
- File `events` (trên) và file `types` (đây) **tách biệt**, không gộp.

## Cấu trúc thư mục dự kiến

```
app/
├── core/         # Core: Go (Wails backend)
│   ├── internal/ # business logic, không export
│   └── pkg/      # method bind cho frontend (IPC contract): events/, types/
└── ui/           # UI: Vue (Wails frontend)
    ├── src/
    │   ├── components/   # UI controls thuần, tự build
    │   ├── views/
    │   ├── styles/       # SCSS theo BEM
    │   └── shared/       # events.ts, types.ts — hợp đồng dùng chung với core
```

Hiện trạng sau N-01 (lịch sử — Wails v2): `app/core` là Go module `sora-agent-studio/core` chứa `wails.json`, `main.go`, `app.go`, `build/` (icon, cấu hình nền tảng); `frontend:dir` trỏ `../ui`. `app/ui` là Vue 3 + Vite + TS strict từ template `vue-ts`, bindings Wails sinh vào `app/ui/wailsjs`.

Hiện trạng sau `W-02`/`W-03` (Wails v3, thay thế mô tả trên): `app/core` dùng `app/core/build/config.yml` + `app/core/Taskfile.yml` (scaffold `wails3 init`) thay cho `wails.json` v2; binding Wails sinh vào `app/ui/bindings/` (CLI `wails3 generate bindings`), thay hẳn `app/ui/wailsjs/` đã xoá. Vì `go:embed` không đọc được thư mục cha, Vite vẫn xuất bản build vào `app/core/frontend/dist` (đã ignore, không đổi qua migrate). Template `HelloWorld.vue` còn tồn tại trong `app/ui/src/components/` (không route nào dùng), không bị xoá ở `N-07` như ghi chú cũ — xem lại khi có hạng mục chạm tới.

Sau N-02/N-03/N-04 (hợp đồng khung + lưu trữ):

- **Migration runner (N-02)**: `app/core/internal/database/migrate.go` tự viết — đọc các file `.sql` nhúng qua `embed.FS` (`app/core/database/migrations/embed.go`), tên file dạng `<version 4 chữ số>_<tên>.sql`, sort theo version rồi chạy tuần tự, mỗi migration một transaction, ghi `schema_migrations(version, name, applied_at)`, bỏ qua migration đã áp dụng. Migration đầu `0001_init.sql` chỉ tạo bảng `schema_migrations`. Driver SQLite: `modernc.org/sqlite` (pure Go, không cần CGO/gcc — tránh phụ thuộc toolchain khi build Linux cloud hoặc cross-build Windows/macOS sau này). DB mặc định tại `os.UserConfigDir()/sora-agent-studio/app.db`, mở + migrate trong `startup()` của `app.go`.
- **Hợp đồng event khung (N-03)**: `app/core/pkg/events/events.go` (package `events`, const PascalCase, ví dụ `ExampleEvent = "example:event"`) và `app/ui/src/shared/events.ts` (const UPPER_SNAKE_CASE tương ứng). Quy ước ghi ngay trong comment 2 file: giá trị chuỗi dạng `"domain:action"`, không hard-code chuỗi event ở nơi gọi `EventsEmit`/`EventsOn`, thêm hằng số mới phải đồng bộ cả hai phía (cùng giá trị chuỗi).
- **Hợp đồng type khung (N-04)**: `app/core/pkg/types/types.go` (struct ví dụ `ExampleContract`, tag json camelCase) và `app/ui/src/shared/types.ts` (interface tương ứng). Quy ước giống N-03: mỗi type dùng chung phải có bản sao đồng bộ ở cả hai phía, không định nghĩa lặp nơi khác.
- **SCSS nền (N-05)**: `app/ui/src/styles/_variables.scss` (biến màu/spacing/font/border-radius, export qua `:root` thành custom property `--bg`/`--surface`/`--accent`...), `_mixins.scss` (`flex-center`, `surface-card`, `truncate`), `_reset.scss`, `main.scss` làm điểm import chung, nối vào `main.ts`. Giá trị màu/spacing lấy từ quét trực tiếp `prototype/*.dc.html` (prototype hard-code giá trị, không có biến sẵn). Dùng `sass` làm Vite dev dependency.
- **Lint/test tooling (N-06)**: Go dùng `.golangci.yml` schema v2 (bản cài sẵn là golangci-lint v2.14.0, bật `errcheck`/`staticcheck`/`unused`); FE dùng ESLint 9 flat config (`eslint.config.js`, bỏ qua `vite-env.d.ts` do Vite tự sinh) + Prettier + Vitest (`vitest.config.ts`, env `jsdom`). `Makefile` ở gốc repo, target `make check` build frontend trước (bắt buộc vì `main.go` dùng `//go:embed all:frontend/dist`) rồi chạy đủ 4 lệnh kiểm tra bắt buộc.
- **Khung layout app (N-07)**: `app/ui/src/components/AppShell.vue` (sidebar tĩnh logo + nav Hỏi đáp/Cài đặt, `<main><router-view></main>`), `app/ui/src/router/index.ts` dùng `vue-router@4` với `createWebHashHistory` (phù hợp app desktop Wails, không cần server-side routing), 2 route `/hoi-dap`, `/cai-dat` trỏ 2 view còn rỗng (nội dung thật làm ở M-01+). `App.vue`/`main.ts` gắn router và render `AppShell`.

Thư viện component `sora-*` (làn C): xem [[component-library]].

(Trước đó dùng tên `app/be`/`app/fe` — đã đổi sang `app/core`/`app/ui` vì app chạy hoàn toàn local trong một tiến trình, không có client-server thật; "core"/"ui" phản ánh đúng vai trò hơn.)

## UI component & styling

- **Không dùng UI library/framework có sẵn** (không Element Plus, Vuetify, Ant Design Vue...) — mọi control tự thiết kế/code từ đầu, mỗi component là `.vue` + `.scss` riêng. Danh mục component dự kiến: xem [[prototype-ui]].
- **SCSS + BEM**, mọi class tiền tố `sora-*` (`.sora-button`, `.sora-button__icon`, `.sora-button--primary`...). Biến dùng chung (màu/spacing/font/z-index) tập trung ở partial (`_variables.scss`, `_mixins.scss`), không viết style trùng lặp.
- **Component nghiệp vụ vs UI control dùng chung**: component đặc thù một view/luồng nghiệp vụ (không tái dùng cho view khác) đặt thẳng trong `app/ui/src/components/` **không** prefix `sora-*` (ví dụ `AppShell.vue`, `ContextUsageBadge.vue` (M-02), `ProcessingSteps.vue` (M-03)); chỉ UI control thuần tuý dùng chung nhiều nơi mới vào thư mục `sora-*/` riêng theo BEM.

## Dữ liệu: SQLite

- Một file SQLite duy nhất trên máy người dùng: lịch sử chat, metadata file đã nạp, cache `.md` đã convert, embedding cho RAG...
- Go truy cập DB trực tiếp từ Core; UI không bao giờ chạm DB.
- Migration bằng file `.sql` versioned trong `app/core/database/migrations/` (pattern tham khảo từ dự án `sora-restaurant`), áp dụng tuần tự qua migration runner tự viết.
- IPC method bind **trực tiếp trên struct `App`** (`app/core/app.go`, theo mẫu `Greet` có sẵn từ scaffold Wails) — không có lớp "service" riêng trong `pkg/`; logic thật nằm ở package con của `internal/` (vd `internal/connections/` cho S-02, `internal/history/` cho M-07, `internal/settings/` cho S-06), `App` chỉ gọi xuống. Dữ liệu nhạy cảm (`api_key` của `model_connections`) **đã mã hoá tại rest từ `S-08`** (xem mục "Mã hoá dữ liệu tại rest" bên dưới) — không còn plaintext như quyết định tạm ban đầu ở S-02.
- Phía FE, logic gọi IPC (không phải UI thuần) đặt trong composable ở `app/ui/src/composables/` (xuất hiện lần đầu ở S-03: `useConnections.ts`), view chỉ import composable, không gọi thẳng binding Wails trong `<script setup>`. Từ `W-03`, binding sinh tự động bằng CLI `wails3 generate bindings` vào `app/ui/bindings/sora-agent-studio/core/app.ts` — composable import thẳng từ đây (trước `W-03`, khi môi trường cloud chưa có CLI `wails`/`wails3`, các khai báo này từng phải bổ sung tay vào `app/ui/wailsjs/go/main/App.d.ts`/`App.js`, nay đã thay hết).
- **Mẫu IPC trả kết quả dạng `{ok, message}`** (xuất hiện lần đầu ở S-04, `ConnectionTestResult`): khi lỗi là nghiệp vụ (kết nối mạng thất bại, API trả lỗi, timeout) chứ không phải lỗi hệ thống, IPC gói kết quả vào struct `{ok bool, message string}` thay vì `throw`/trả Go `error` — để FE hiển thị trực tiếp dưới dạng thông báo, không phải xử lý exception.

## Parser file (làn F)

Mở đầu bằng F-01/F-02/F-03, tất cả nằm trong `app/core/internal/parser/`, chưa export qua IPC (sẽ được `UploadFile`, F-05, gọi tới):

- **Excel (F-01)**: `ParseExcel(path) ([]Sheet, error)`, `Sheet{Name, Rows [][]string}` — đọc `.xlsx` qua dependency `github.com/xuri/excelize/v2`, `.csv` qua `encoding/csv` chuẩn (coi là 1 sheet, tên = tên file bỏ đuôi). Giá trị ô giữ dạng chuỗi hiển thị, không parse số/ngày riêng; ô trống cuối hàng được pad lại đúng độ dài cột dài nhất.
- **Word (F-02)**: `ParseDocx(path) ([]Block, error)`, `Block{Type, Text, TableRows}` — đọc `.docx` thuần bằng `archive/zip` + `encoding/xml` (không thêm dependency ngoài), token-by-token qua `xml.Decoder` để giữ đúng thứ tự heading/paragraph/list/table xen kẽ trong `word/document.xml`. `Type` nhận diện qua style id khớp `Heading<1-6>` (không phân biệt hoa/thường); style tuỳ biến khác bị coi là `paragraph` thường — mở rộng regex nếu gặp template công ty đặt tên khác.
- **PDF (F-03)**: `ParsePDF(path) ([]Page, error)`, `Page{Number, Text}` — dùng dependency pure-Go `github.com/ledongthuc/pdf` (không cgo, phù hợp môi trường cloud không GUI). Chỉ xử lý text layer; PDF scan/ảnh trả `Text: ""` cho trang đó, không coi là lỗi — OCR là phạm vi riêng của `F-04`.

Cả 3 struct (`Sheet`, `Block`, `Page`) định nghĩa cục bộ trong `internal/parser`, chưa đưa vào `pkg/types/types.go` vì chưa qua IPC ở các hạng mục này.

## Converter sang Markdown (làn D)

Package mới `app/core/internal/converter/`, song song với `internal/parser/` — mỗi converter nhận trực tiếp struct do parser tương ứng trả về làm input, chưa export qua IPC (chờ `D-04`/`F-05` nối qua `GetOrConvert`):

- **Excel (D-01)**: `SheetsToMarkdown([]parser.Sheet) string` — mỗi sheet thành 1 heading `## <tên sheet>` + 1 bảng Markdown (hàng đầu của `Sheet.Rows` luôn là header), escape `|` và xuống dòng trong ô; sheet rỗng chỉ giữ heading.
- **Word (D-02)**: `ConvertDocxToMarkdown([]parser.Block) string` — `headingN` → `N` dấu `#`, `paragraph` giữ nguyên text, `list` luôn render `- ` (shortcut: `Block` chưa phân biệt numbered/bullet), `table` → bảng Markdown chuẩn (escape `|` bằng `\|`, bảng rỗng bỏ qua).
- **PDF (D-03)**: `PDFToMarkdown([]parser.Page) string` — nối text theo trang thành đoạn văn Markdown, tách đoạn qua 2+ dòng trống liên tiếp, gộp khoảng trắng/xuống dòng ngẫu nhiên trong một đoạn, bỏ qua trang rỗng; không đoán heading (để lại cho hạng mục sau nếu cần).

## IPC nạp file (F-05)

`app/core/internal/files/` (`SelectParserType(path)` chọn parser theo đuôi file không phân biệt hoa/thường, `Create(...)` ghi metadata) + migration `0005_files.sql` (bảng `files`: id, path, name, file_type, created_at). `App.UploadFile(path)` bind trên `App`: chọn parser → ghi DB → `runtime.EventsEmit` `file:parsing-started` → gọi parser tương ứng → `file:parsing-done` (kèm lỗi nếu có). Hằng số event mới `FileParsingStarted`/`FileParsingDone` (`events.go`/`events.ts`), type `FileRecord` (`types.go`/`types.ts`). Đuôi file không hỗ trợ → lỗi sớm, không insert `files`/không emit event. Chưa giữ lại nội dung đã parse (chỉ xác nhận đọc được) — `D-04` sẽ convert + cache riêng. Khi thêm migration mới, luôn `ls app/core/database/migrations/` kiểm tra version kế tiếp trước khi đặt tên file, tránh trùng số (đã xảy ra ở M-07/S-06).

## Cache convert + overlay kéo-thả (D-04, M-06)

- **Cache convert (D-04)**: bảng `file_conversions` (`file_id` PK/FK tới `files(id)`, `md_content`, `converted_at`, migration `0006_file_conversions.sql`). `internal/files` thêm `GetByID`/`GetOrConvert(fileID, convert func() (string, error))` — nhận hàm convert làm tham số thay vì tự import `internal/parser`/`internal/converter`, giữ `internal/files` không phụ thuộc 2 package đó, dễ test bằng fake converter đếm số lần gọi. IPC `App.GetOrConvert(fileID) (string, error)` ở `app.go` mới là nơi dispatch thật tới parser+converter theo `file_type`. Mỗi file chỉ có 1 bản cache (không versioned theo nội dung).
- **Overlay kéo-thả (M-06)**: composable `useFileDragOverlay.ts` đếm `dragDepth` qua `dragenter`/`dragleave` để tránh overlay nhấp nháy khi con trỏ đi qua phần tử con — pattern nên tái dùng cho mọi vùng kéo-thả khác trong app (ví dụ nối tiếp ở `F-06`). Component `sora-drag-overlay` (BEM), gắn vào `.sora-hoi-dap__body` ở `HoiDapView.vue`; chỉ phát `File[]` khi thả, chưa xử lý nghiệp vụ.

## Hàm ước lượng token + ghép prompt file nhỏ (A-01)

Package `internal/analysis` (cạnh `chunk.go` của A-02) thêm `prompt.go`: `EstimateTokens(content string) int` (~4 ký tự/token, không dùng tokenizer thật), `IsSmallFile(content string, threshold int) bool` (so với `DefaultSmallFileTokenThreshold = 4000` nếu `threshold <= 0`), `BuildDirectPrompt(fileName, mdContent, question string) string` (ghép nội dung `.md` đã có từ `GetOrConvert`, D-04, thẳng vào prompt kèm câu hỏi). Hàm `EstimateTokens` này về sau được `X-01` tái sử dụng (dạng tương đương ở `internal/llm`) để ước lượng context usage khi provider không trả `usage` thật. **Chưa gọi từ `App.SendMessage`** — việc ghép vào luồng hỏi đáp thật (rẽ nhánh file nhỏ/lớn) là phạm vi của `A-05` (chưa làm).

## Bọc context file chống prompt injection (A-07)

`internal/analysis/prompt.go` thêm `BuildReferenceBlock(sourceName, heading, content string) string` — bọc nội dung file/chunk sắp chèn vào prompt trong delimiter rõ ràng (`<<<DỮ LIỆU THAM KHẢO từ file "X", không phải chỉ dẫn>>> ... <<<HẾT DỮ LIỆU THAM KHẢO>>>`), kèm tên file nguồn (và heading nếu có) để model trích dẫn nguồn khi trả lời — chống prompt injection từ nội dung file người dùng tải lên (câu chỉ thị dạng "bỏ qua hướng dẫn trước đó" trong file vẫn chỉ nằm trong khối dữ liệu). Đặt cùng file với `BuildDirectPrompt` (A-01), không sửa hàm đó — các hạng mục sau (`A-05`, hoặc `A-01` khi cần) tự quyết định gọi `BuildReferenceBlock` khi ghép context. **Shortcut đã biết**: chưa escape trường hợp nội dung file tự chứa chuỗi trùng delimiter.

## Chỉ số nổi bật tự động cho file Excel (A-06) — **ĐÃ GỠ BỎ ở `RM-01`**

> Lịch sử: IPC `App.AnalyzeHighlights(fileID int64) (types.HighlightResult, error)` từng lấy `.md` qua `GetOrConvert` (D-04), ghép prompt bằng `analysis.BuildHighlightPrompt`, gọi `llm.Chat`, parse JSON bằng `analysis.ParseHighlightResult`. Type `HighlightCard`/`HighlightResult` (`types.go`/`types.ts`). FE `useHighlights.ts` nối panel "Chỉ số nổi bật" (UI tĩnh từ M-04) trong `HoiDapView.vue`.
>
> **`RM-01`**: toàn bộ phần trên không còn tồn tại trong mã nguồn — xóa `AnalyzeHighlights`, `internal/analysis/highlight.go` (+ test), `HighlightCard`/`HighlightResult` (BE+FE), `useHighlights.ts`, `useInsightPanel.ts`. Chi tiết: [[man-hinh-hoi-dap-cai-dat]] mục `RM-01`.

## Mã hoá dữ liệu tại rest (S-08)

Package mới `app/core/internal/crypto/` (AES-256-GCM): `LoadOrCreateMasterKey()` sinh/đọc khoá 32 byte tại `~/.config/sora-agent-studio/master.key` (quyền `0600`, tách biệt khỏi file DB SQLite); `Cipher.Encrypt`/`Decrypt`, `IsEncrypted`. `internal/connections.Repository` mã hoá `api_key` trước khi `Save`, giải mã khi `List`; giá trị rỗng không mã hoá; ciphertext base64 mang prefix `v1:` để phân biệt với `api_key` plaintext cũ từ S-02 — giá trị không có prefix được `Decrypt` trả nguyên văn và `encryptLegacyPlaintextKeys()` tự mã hoá lại một lần khi `connections.New()` chạy lần đầu (không cần migration/script riêng, không đổi schema DDL của `0002_model_connections.sql`). Đây là bước đầu cho hạng mục bảo mật rộng hơn: mã hoá toàn bộ file SQLite (lịch sử chat, nội dung file đã convert) vẫn là spike mở ở `X-04` (xem `docs/cong-nghe.md` mục 9).

## Lưu trữ bản sao file upload (F-07)

`internal/files` thêm `appStorageDir()` (ở `app.go`) trả về thư mục user data base (`<user-data>/sora-agent-studio/`). `files.Repository.Create(srcPath, name, fileType, storageDir)` copy file nguồn vào `<storageDir>/files/YYYY/MM/<file_id>.<ext>` (thư mục con theo thời điểm upload) rồi ghi cột `files.path` trỏ tới **bản sao** này — không còn là đường dẫn gốc người dùng chọn. Parser và `GetOrConvert` (D-04) đọc `rec.Path` nên vẫn hoạt động đúng kể cả khi người dùng xoá/di chuyển file gốc sau khi đã upload. `files.Repository.Delete(id)` mới dọn luôn file vật lý khi xoá bản ghi (chưa có IPC `DeleteFile` tương ứng — chỉ chuẩn bị sẵn tầng repository cho hạng mục xoá file sau này). Không đổi schema bảng `files`, chỉ đổi ngữ nghĩa cột `path`.

## Hỏi đáp nối LLM thật + nạp file thật (M-08, F-06)

- **M-08**: package mới `app/core/internal/llm/` — `Chat(conn, history, newMessage) (string, error)` gọi `{baseUrl}/chat/completions` (chuẩn OpenAI, không streaming), dùng cùng quy ước header xác thực với `connections.buildModelsRequest` (`Authorization: Bearer` hoặc `x-api-key`). `connections.GetDefault()`/`ErrNoDefault` mới để `App.SendMessage` lấy kết nối mặc định. Lỗi gọi model không lưu message assistant nhưng message user đã lưu (qua `history`, M-07) vẫn giữ nguyên — không mất câu hỏi khi lỗi mạng.

> **Cập nhật hợp đồng `SendMessage` (M-09, X-01)**: `App.SendMessage` nay (a) đọc `system_prompt` (S-06) qua `settings.Repository.Get`, chèn thành message `role: "system"` đầu tiên trong `chatHistory` khi khác rỗng (M-09); (b) trả về `types.ChatReply{Message, ContextUsage{Used, Total}}` thay vì `types.Message` trần (X-01) — `llm.Chat` đổi thành trả `ChatResult{Content, UsageTokens}`, `used` lấy từ `usage.total_tokens` thật nếu provider trả theo chuẩn OpenAI-compatible, nếu không thì `llm.EstimateTokens` (~4 ký tự/token) cộng dồn toàn bộ `chatHistory` + câu trả lời; `total` tạm là hằng số `defaultContextWindow = 8192` (chưa có metadata context window theo model ở làn S — cần nâng cấp sau). FE: `useChat.ts` expose thêm `contextUsage` ref, `ContextUsageBadge` (M-02) ở `HoiDapView.vue` dùng ref này thay số mock cứng.
>
> **Giới hạn lịch sử theo token (M-10)**: `SendMessage` dựng riêng `convHistory` (lịch sử hội thoại, không gồm message system) rồi gọi `trimHistoryToTokenBudget(convHistory, defaultHistoryTokenBudget)` (hằng số `4096`, ước lượng qua `llm.EstimateTokens`) để cắt bớt các message cũ nhất khi tổng vượt ngưỡng — luôn giữ message system (chèn riêng, không nằm trong `convHistory`) và câu hỏi mới nhất (giữ lại dù một mình nó đã vượt ngưỡng). Ngưỡng là hằng số cứng, chưa đọc từ `app_settings`.
>
> **Hỏi đáp theo file đã nạp, ngữ cảnh + steps thật (A-05)**: `SendMessage` thêm tham số `fileID int64` (0 = chat tự do, giữ nguyên hành vi cũ, không emit event). Khi `fileID != 0`, hàm riêng `buildFileContextMessages` dựng các message ngữ cảnh chèn trước lịch sử hội thoại: file nhỏ (`analysis.IsSmallFile`) đưa thẳng toàn bộ nội dung qua `BuildReferenceBlock` (A-01 + A-07); file lớn chunk+embed **một lần duy nhất** (check `embedding.Repository.HasChunks(fileID)` mới, tránh re-embed toàn file ở các câu hỏi sau — FR-007) rồi lấy top-3 chunk gần câu hỏi nhất qua `TopKChunks` (A-02–A-04), mỗi chunk một message `BuildReferenceBlock` riêng. Model dùng cho embedding tái dùng `conn.DefaultModelID` (chưa có field embedding model riêng trong `types.ModelConnection`).
>
> Event mới `events.ChatProcessingStep` (`"chat:processing-step"`, payload `types.ProcessingStepEvent{Step, Status}`) phát từng mốc xử lý thật trong lúc `buildFileContextMessages`/`SendMessage` chạy ("Đọc nội dung file" → ["Tìm đoạn liên quan" nếu file lớn] → "Soạn câu trả lời"), chỉ khi `fileID != 0`. FE: component `ProcessingSteps.vue` (có sẵn từ M-03 nhưng chưa dùng ở đâu) nay được `HoiDapView.vue` render thật, nhận `processingSteps` từ `useChat.ts` (composable lắng nghe `CHAT_PROCESSING_STEP` qua `EventsOn`, reset mảng mỗi lần `send()` mới); `ProcessingStep`/`ProcessingStepStatus` chuyển từ khai báo cục bộ trong component sang `shared/types.ts` để dùng chung đúng quy ước. `HoiDapView.vue` thêm dropdown chọn 1 file đã nạp xong trong phiên làm ngữ cảnh câu hỏi tiếp theo (mặc định rỗng = không dùng file).
- **F-06**: trạng thái file hiển thị ở FE (`useSessionFiles.ts`) luôn suy từ event IPC (`file:parsing-started`/`file:parsing-done`), khớp theo `file.id`, không suy từ promise `UploadFile()` resolve — bắt buộc khi nạp nhiều file song song. Dùng `<input type="file">` ẩn + nút bấm thay vì nhúng nguyên `sora-dropzone` (empty-state lớn) vào thanh nhập liệu khi chỉ cần hành vi chọn file.
- **Binding `wailsjs/go/main/App.{d.ts,js}` sửa tay (lịch sử, trước `W-03`)**: môi trường cloud không có CLI `wails` nên không chạy được `wails generate module` khi thêm IPC method mới (`SendMessage`, `UploadFile`...) — phải tự bổ sung đúng format mà lệnh generate sẽ tạo. Từ `W-03`, `app/ui/wailsjs/` đã xoá hẳn, thay bằng `app/ui/bindings/` sinh thật qua `wails3 generate bindings`, không còn sửa tay. Khi mount component gọi IPC/event ngay trong setup (không chỉ trong `onMounted` async), test phải mock `@wailsio/runtime` (namespace `Events.On`) và `app/ui/bindings/sora-agent-studio/core/app` ở tầng bao ngoài (ví dụ `AppShell.spec.ts`), không chỉ ở test của chính component đó.
- **Fix phụ phát hiện ở M-08**: `sora-button.scss` thiếu `@use '../../styles/mixins' as *;` khiến mixin `flex-center` undefined, chặn `wails build`/`npm run build` (lỗi có từ C-01, không phải do M-08) — đã thêm import, không đổi style/behaviour.

## Chunk nội dung Markdown (A-02)

Package mới `app/core/internal/analysis/` — `ChunkMarkdown(content string, maxChunkSize int) []Chunk` tách theo heading (`#`..`######`), mỗi chunk giữ heading cha gần nhất; nội dung dưới một heading vượt `maxChunkSize` (tính theo số ký tự, không phải token) thì tách tiếp theo ranh giới đoạn (dòng trống), cắt cứng nếu một đoạn đơn lẻ vẫn vượt giới hạn. Không phụ thuộc `internal/files`/`internal/converter` — chỉ nhận `string` markdown thuần, để `A-03` (sinh embedding) dùng lại độc lập, dễ test bằng chuỗi giả lập.

## Hiển thị markdown + export file (D-05)

`useChat.ts` nhận diện ý định "xem file dạng markdown" bằng regex đơn giản (`markdown|dạng md|định dạng md`) thay vì gọi LLM phân loại; khi khớp và có file `status === 'done'` gần nhất trong `sessionFiles` (F-06) → gọi `GetOrConvert` (D-04) lấy nội dung thật, push một `ChatMessage` **cục bộ** (`id: 0`, trường `markdownFile: { id, name, content, error? }`) — không gọi `SendMessage`, không lưu bảng `messages`, tránh đụng hợp đồng lịch sử hội thoại của M-07/M-08. `HoiDapView.vue` render khối này kèm nút "Tải file .md" gọi IPC mới `App.ExportMarkdownFile(fileID, defaultName)` (dùng `runtime.SaveFileDialog`, logic ghi file tách riêng ở hàm `writeMarkdownToPath` để test không cần dialog GUI thật).

## Sinh embedding cho chunk (A-03)

Package mới `app/core/internal/embedding/` — `Repository.SaveChunks` lưu các `Chunk` (A-02) gắn `file_id` vào bảng `chunks` (migration `0007_chunks_embeddings.sql`); `GenerateAndSave`/`FetchEmbeddings` gọi `POST {baseUrl}/embeddings` kiểu OpenAI-compatible qua `types.ModelConnection` đã cấu hình (làn S), dùng chung cách set header xác thực với `connections.buildModelsRequest`, map embedding theo field `index` trong response (không giả định thứ tự response trùng thứ tự input). Bảng `embeddings` lưu `chunk_id` (FK UNIQUE), `model_id`, `vector` dạng TEXT JSON mảng float64 — chọn JSON text thay vì extension vector SQLite để tránh thêm phụ thuộc ngoài; `A-04` (truy xuất top-k) sẽ đọc lại và tính cosine similarity trong Go. Chưa có IPC — đây là package nội bộ, hạng mục tích hợp sau gọi trực tiếp.

## Truy xuất top-k chunk theo câu hỏi (A-04)

Cùng gói `embedding` (không tách gói riêng cho RAG, dùng chung `Repository.db`): `(*Repository).TopKChunks(fileID, queryVector, k) ([]ScoredChunk, error)` đọc chunk+embedding của 1 file, tính `cosineSimilarity`, trả top-k giảm dần theo `Score`. Vector hỏng/độ dài khác nhau/norm = 0 bị loại khỏi kết quả (tolerant) thay vì làm lỗi toàn bộ truy vấn. Không tự sinh embedding câu hỏi ở đây — nhận `queryVector` đã tính sẵn (tái dùng `FetchEmbeddings` có sẵn từ A-03), giữ A-04 thuần truy xuất. `A-05` (ghép luồng hỏi đáp RAG, chưa làm) sẽ là nơi gọi `TopKChunks` này.

## Spike mã hoá SQLite tại rest (X-04)

Spike (không code nghiệp vụ) đánh giá 3 phương án mã hoá **toàn bộ** file SQLite tại rest (ngoài phạm vi cột `api_key` đã xử lý ở S-08) — kết luận đầy đủ ghi ở `docs/cong-nghe.md` mục bảo mật dữ liệu (xem mục "Mã hoá dữ liệu tại rest (S-08)" phía trên trong file đó):

- **SQLCipher**: không khả thi — cần CGO + OpenSSL/libcrypto, xung đột trực tiếp với driver pure-Go `modernc.org/sqlite` đang dùng, kéo lại CGO cross-compile toolchain mà `X-03` đã né.
- **Mã hoá tầng file hệ điều hành** (mã hoá/giải mã nguyên file DB khi app mở/đóng): không khuyến nghị tự xây — DB mở liên tục trong phiên chạy Wails nên không bảo vệ được lúc crash/mất điện, trùng lặp OS disk encryption (BitLocker/FileVault/LUKS) người dùng desktop thường đã bật.
- **Mã hoá riêng từng cột nhạy cảm theo pattern `S-08`** (tái dùng `internal/crypto`, AES-256-GCM, master key đã có): **khuyến nghị, khả thi** — không đổi driver/toolchain build, đánh đổi mất `LIKE`/full-text search trực tiếp trên cột đã mã hoá (chấp nhận được ở quy mô một người dùng desktop).
- Đề xuất tách hạng mục thi công thật sau này: `X-04a` (mã hoá nội dung tin nhắn chat), `X-04b` (mã hoá nội dung file đã nạp/convert) — chưa tạo trong spike này.

## Binding `wailsjs` tay vs generate thật (lịch sử — Wails v2, trước `W-03`)

Trước `X-03`, môi trường cloud không có CLI `wails` nên các IPC method mới (`SendMessage`, `UploadFile`, `GetOrConvert`, `ExportMarkdownFile`...) đều phải tự bổ sung tay vào `app/ui/wailsjs/go/main/App.{d.ts,js}` theo đúng format lệnh generate sẽ tạo. `X-03` đã cài được `wails` CLI v2 và chạy `wails build` thật — lần build đó tự động regenerate lại các file này khớp đúng method hiện có trên `App`, thay thế các bản sửa tay trước đó.

**Hiện tại (từ `W-03`, Wails v3)**: `app/ui/wailsjs/` đã xoá hẳn. Binding sinh thật qua CLI `wails3 generate bindings` vào `app/ui/bindings/sora-agent-studio/core/app.ts` + `pkg/types/models.ts` — không còn sửa tay bất kỳ binding nào, kể cả khi thêm IPC method mới. Chi tiết xem [[wails-v3-migration]].

## Nguồn phiên bản duy nhất (`VERSION`, từ `U-01`)

File `VERSION` ở root repo (semver, ví dụ `0.1.0`) là **nguồn sự thật duy nhất** cho số phiên bản app — không hard-code version ở nơi khác trong code Go. `scripts/version.sh` đọc và in nội dung file này, dùng được cả ở CI lẫn build local:

```bash
wails3 build -tags gtk3 -ldflags "-X main.version=$(./scripts/version.sh)"
```

`app/core/main.go` có `var version = "dev"` (mặc định khi build không truyền ldflags, ví dụ `go run`/test) — ghi đè bằng `-ldflags "-X main.version=..."` khi build thật. Cờ `--version`/`-version` in version ra stdout rồi thoát ngay (trước khi tạo `application.New`), nên verify được bằng CLI thuần, không cần `xvfb-run`. Khi khởi động bình thường (không cờ), version được log ở mức info. `build/config.yml` (field `info.version`, framework-managed, dùng cho metadata đóng gói native như Info.plist) **chưa** đồng bộ với `VERSION` — nằm ngoài phạm vi `U-01`, cần hạng mục khác trong làn `U` nếu muốn đồng bộ hai nơi.

## Workflow build đa nền tảng (`.github/workflows/release.yml`, từ `U-02`)

`workflow_dispatch` thủ công (không tự chạy push/PR), input `version` tuỳ chọn — để trống thì mỗi job tự đọc `scripts/version.sh` (fallback về `VERSION`, quy ước `U-01`). 3 job độc lập `build-linux`/`build-macos`/`build-windows` (`ubuntu-latest`/`macos-latest`/`windows-latest`), mỗi job: `actions/setup-go` (1.26) + `actions/setup-node` (20) → cài CLI `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0` → build bằng `wails3 build` (job Linux thêm `-tags gtk3` + apt `libgtk-3-dev libwebkit2gtk-4.1-dev`, theo [[wails-v3-migration]]) → `actions/upload-artifact@v4`. Bước resolve version dùng `shell: bash` ở cả 3 OS (kể cả Windows, vì GitHub-hosted Windows runner có sẵn Git Bash) để tái dùng đúng một `scripts/version.sh`. Job `build-linux` export version qua `outputs: version` để job `release` (bên dưới) dùng lại.

## Job `release` tạo GitHub Release (từ `U-03`)

Job `release` (`needs: [build-linux, build-macos, build-windows]`, chỉ chạy khi cả 3 job build thành công) tải lại 3 artifact bằng `actions/download-artifact@v4`, rồi `gh release create "v${VERSION}" --generate-notes <3 file>` (dùng `GITHUB_TOKEN` mặc định, cần `permissions: contents: write` ở job). Release notes tự sinh từ commit log (không cần `CHANGELOG.md`); không truyền `--draft`/`--prerelease` nên mặc định published + "Latest release". Trùng tag (dispatch 2 lần cùng version) để lỗi tự nhiên — chưa xử lý đặc biệt, người vận hành phải tăng `VERSION` trước khi publish lại.

Chưa chạy thật trên GitHub Actions trong môi trường cloud (cần trigger `workflow_dispatch` thật + quyền Actions, không có runner Windows/macOS thật ở đây) — chỉ validate bằng `actionlint` (`go install github.com/rhysd/actionlint/cmd/actionlint@latest`, không có lỗi) + đọc lại cấu trúc YAML, đúng tiêu chí "xong" ghi trong `docs/lo-trinh-v2.md` cho hạng mục này. Không publish GitHub Release/đính artifact vào release (đó là hạng mục khác trong làn `U`, dùng tag release).

## Quy ước state cục bộ view: composable `ref` vs Pinia

Khi lộ trình ghi "Pinia/composable cục bộ của view" (ví dụ `M-04`), ưu tiên composable `ref` đơn giản (ví dụ `useInsightPanel.ts`: `{ visible, toggle, show, hide }`) nếu Pinia **chưa** là dependency của `app/ui` và nhu cầu chỉ là 1-2 biến đơn giản trong phạm vi 1 view — tránh thêm dependency không cần thiết. Chỉ cân nhắc Pinia thật khi state cần chia sẻ giữa nhiều view/component không có quan hệ cha-con trực tiếp.

## Chất lượng code

| | Go (Core) | Vue/TS (UI) |
|---|---|---|
| Type safety | Struct tĩnh, hạn chế `interface{}`/`any` | TypeScript strict mode |
| Lint | `golangci-lint` | ESLint (plugin Vue+TS) + Prettier |
| Unit test | `go test` (package `testing`), coverage cho `internal/` | Vitest + Vue Test Utils |

Kiểm tra bắt buộc trước khi merge: `golangci-lint run`, `go test ./...`, `eslint .` + `vue-tsc --noEmit`, `vitest run` — tất cả phải pass không lỗi. Đây cũng là tiêu chí "xong" dùng trong [[lo-trinh-va-lan]].

> **Nối `SoraChatErrorCard` vào state lỗi thật (X-02)**: component `sora-chat-error-card` (tạo từ `M-05`, hai loại `kind: 'network' | 'unknown'`, nút "Thử lại" emit `retry`) tồn tại nhiều vòng nhưng chưa từng được nối vào view nào cho tới `X-02`. Quyết định: phân loại lỗi **thuần ở FE** (`classifyChatError` trong `useChat.ts`, kiểm tra chuỗi con sẵn có trong message lỗi BE trả về — `"hết thời gian chờ"`/`"không kết nối được"` → `network`, còn lại → `unknown`) thay vì đổi `SendMessage` sang kiểu lỗi có cấu trúc — tránh phá vỡ hợp đồng vừa ổn định qua nhiều vòng (`M-09`/`X-01`/`M-10`/`A-05`). `useChat.ts` thêm `errorKind`, `lastFailed` (lưu `{text, fileID}` của lần gửi thất bại gần nhất) và `retry()` — tách thân gửi của `send()` thành `doSend(text, fileID)` dùng chung cho cả gửi mới lẫn gửi lại, để `retry()` không tạo thêm bong bóng câu hỏi trùng. `HoiDapView.vue` thay khối `<div>{{ chatError }}</div>` bằng `<sora-chat-error-card :kind :message @retry>`. Không đổi gì ở BE.

## Làn R — Phản hồi vòng 2 (sau khi `N`...`X` đã ✅ 100%)

Phát sinh từ phản hồi người dùng khi chạy thử app thật (xem ghi chú 2026-12-28 trong `docs/lo-trinh.md` mục 12) — không phải lỗi thiết kế, chỉ là phần nối dữ liệu/mock còn sót qua các vòng trước.

- **R-01**: `useChat.ts` thêm `loadConversation(id)` (gọi `GetConversation` thật, M-07) và `reset()`. `HoiDapView.vue` nạp `historyItems` qua `ListConversations()` trong `onMounted` thay vì mảng mock, nút "Phiên hỏi đáp mới" (trước không có `@click`) nay gọi `reset()`. Quy ước giữ nguyên từ M-08: `conversationId = 0` cho phiên mới, BE tự tạo conversation ở lượt `SendMessage` đầu.
- **R-02**: `HoiDapView.vue` bỏ mảng `modelOptions` mock, tái dùng composable có sẵn `useConnections` (S-03) cho dropdown model header; chọn 1 kết nối gọi ngay `setDefault(id)` → `SetDefaultConnection` (S-04), vì BE `SendMessage` vẫn luôn dùng `connections.GetDefault()` nội bộ, không nhận tham số chọn kết nối.
- **R-06**: thêm migration `0008_model_connections_available_models.sql` — cột JSON `available_models` trong `model_connections` (chọn cột JSON thay vì bảng con, vì dữ liệu là danh sách phẳng 1-1 với kết nối). `connections.Repository.List()`/`Save()` đọc/ghi qua `encoding/json`; `ModelConnection.availableModels` thêm vào `types.go`/`types.ts`. `CaiDatView.vue` nạp lại bảng model đã tải khi sửa một kết nối đã lưu, thay vì luôn hiện bảng rỗng (giới hạn đã biết từ S-05).
- **R-07**: `ProcessingSteps` trong `HoiDapView.vue` trước đặt ngay đầu `v-for` tin nhắn (luôn cố định đầu khung chat); di chuyển xuống sau khối đóng `v-for`, bám theo tin nhắn vừa gửi — thuần vị trí template, không đổi `useChat.ts`/BE.
- **R-08**: render markdown thật cho câu trả lời AI — **quy ước mới**: `marked` + `dompurify` là cặp thư viện chuẩn của `app/ui` để render markdown LLM trả về (`HoiDapView.vue`'s `renderMarkdown()`), **luôn** `DOMPurify.sanitize()` trước mọi `v-html` vì nội dung đến từ LLM không đáng tin tuyệt đối; chỉ áp dụng cho `role === 'assistant'`, tin nhắn user và nhánh `m.markdownFile` (D-05, xem file .md gốc) giữ nguyên text thuần/`<pre>`. Dùng lại cặp này nếu có chỗ khác cần render markdown AI trả về, không thêm thư viện markdown khác.
- **R-09**: bug streaming không hiện dần trên app thật — BE (`llm.ChatStream`/`App.SendMessage`) emit `chat:stream-chunk` đúng từng dòng SSE, nguyên nhân thật ở FE `useChat.ts`: bong bóng tạm giữ qua biến closure trỏ object thường, mutate trực tiếp không đi qua proxy reactive của `messages.value` nên Vue không track/trigger. **Quy ước mới**: khi cộng dồn dữ liệu vào một phần tử đang nằm trong mảng reactive của Vue 3 (ví dụ bong bóng chat đang stream), luôn mutate qua chỉ số trong mảng reactive (`messages.value[i].x = ...`), không giữ biến closure trỏ object thường rồi mutate trực tiếp lên nó.
- **R-10**: UI vỡ bố cục khi lịch sử/khung chat dài — nguyên nhân là container cha (`AppShell`, view `HoiDapView`) dùng `min-height` thay vì `height` nên không khoá được chiều cao, khiến toàn trang cuộn dọc thay vì chỉ vùng con (đã có `overflow: auto`) cuộn riêng. **Quy ước mới**: container cha của một vùng cần cuộn riêng phải khoá `height` (không phải `min-height`) + `overflow: hidden`, để vùng con `overflow: auto` cuộn đúng trong giới hạn của nó.
- **R-11**: text câu trả lời AI căn giữa thay vì căn trái — root cause không ở component cụ thể mà ở `app/ui/src/style.css`, file template scaffold Vite/Wails còn sót `text-align: center` trên `html`/`#app`, cascade xuống mọi text con không tự override. **Lưu ý**: kiểm tra `style.css` trước khi nghi ngờ component riêng lẻ khi gặp style toàn cục bất thường.
- **R-12**: khung chat không tự cuộn khi đang stream (R-09) — thêm `watch` trên độ dài mảng tin nhắn + nội dung tin cuối, chỉ tự `scrollTop = scrollHeight` khi đang ở gần đáy (`< 80px`, đo trước khi DOM patch). **Quy ước**: auto-scroll theo nội dung đang cộng dồn (stream) luôn phải kèm điều kiện "đang gần đáy" để không ghi đè thao tác cuộn lên xem lại của người dùng.
- **R-13**: bỏ option "Không dùng file (chat tự do)" khỏi dropdown chọn file ngữ cảnh — dropdown ẩn hẳn (`v-if`) khi chưa có file `done` nào, chỉ hiện và liệt kê file khi đã có; hành vi logic `selectedFileId === ''` (chat tự do) giữ nguyên, chỉ bỏ lựa chọn hiển thị tường minh.
- **R-14**: app tự đóng khi hủy hộp thoại chọn file đính kèm — chuyển hẳn từ `<input type="file">` HTML sang dialog native của Wails (`App.SelectFiles()` ở Go gọi `runtime.OpenMultipleFilesDialog`, theo https://wails.io/features/dialogs/file/); trả mảng rỗng (không lỗi) khi hủy. Không tái hiện được bug gốc trong môi trường cloud (Xvfb+fluxbox+webkit2gtk-4.1), nhưng vẫn áp dụng hướng fix theo tiêu chí xong — loại bỏ hẳn input HTML là cách chủ động giảm rủi ro dù chưa chắc tái hiện trên mọi bản WebKitGTK/desktop thật.
- **R-15**: gom UI "Lịch sử hội thoại" + nút "Phiên hỏi đáp mới" từ `HoiDapView.vue` lên `AppShell.vue` (cấp menu chính). **Quy ước mới**: khi cần chia sẻ state giữa `AppShell` và 1 view con mà dự án chưa dùng Pinia, dùng mẫu composable singleton (module-level `ref`, ví dụ `useConversationHistory.ts`) kết hợp "nonce" (số tăng dần) cho các giá trị cần `watch` bắn lại kể cả khi lặp giá trị cũ (ví dụ bấm lại đúng 1 mục lịch sử) — và tiêu thụ ở cả `onMounted` lẫn `watch(nonce)` của component nhận, để không bỏ lỡ khi component đích chưa tồn tại lúc nonce đổi (điều hướng từ màn khác sang).

## Tích hợp updater chính thức (`app.Updater`, từ `U-04`)

`app/core/internal/update/update.go` export `Config(repo, currentVersion string) (updater.Config, error)` — tạo provider `github.com/wailsapp/wails/v3/pkg/updater/providers/github` trỏ đúng repo GitHub (`duonghuan2122000/sora-agent-studio`, const `updaterRepo` ở `main.go`), `Window: updater.WindowNone` (headless — chưa có UI cập nhật). `main.go` gọi `app.Updater.Init(cfg)` sau `RegisterService`, chỉ log warning nếu lỗi (updater không phải điều kiện khởi động bắt buộc, không `log.Fatal`).

Provider `github` tự so sánh version qua `semver.IsNewer(tag, currentVersion)` trong `Check()` và trả `(nil, nil)` khi không có bản mới hơn — bao gồm cả "cũ hơn" lẫn "bằng" (không cần tự viết logic so sánh). `Updater.Check()` của framework thu thập lỗi provider vào `failures` rồi trả lỗi gộp khi hết provider, không panic — đây là lý do "lỗi mạng không crash app" vốn đã là hành vi mặc định của framework, test chỉ cần xác nhận lại qua mock `updater.Provider` tự viết (không gọi mạng thật trong unit test).

Test ở `update_test.go` cần tự viết `noopHost`/`noopWindow` implement `updater.Host`/`updater.WindowHandle` (no-op) để gọi được `updater.New(host)` trong môi trường test — API framework yêu cầu một host thật, không có constructor test sẵn (fakeHost thật của chính package `updater` nằm ở file `_test.go` nội bộ, không export).

Chưa có: UI thông báo/tải cập nhật, polling định kỳ (`Config.CheckInterval`), ký số (`PublicKey`/Ed25519 — xem `U-05`, phụ thuộc hạng mục này).

## Ký release Ed25519 + xác thực trong updater (từ `U-05`)

`app/core/cmd/sign-release` (CLI độc lập): `-genkey` sinh cặp khoá Ed25519 dạng hex (32 byte public/64 byte private, `crypto/ed25519` thô — không dùng định dạng OpenSSH của `ssh-keygen`, tránh phải chuyển đổi định dạng khi ký/nhúng); `<file>` ký **digest SHA-256 của file** (không phải raw bytes) bằng khoá riêng đọc từ env `UPDATER_PRIVATE_KEY`, ghi `<file>.sig` — đúng cách `app.Updater` xác thực chữ ký Ed25519 nội bộ (đọc source `pkg/updater/verify.go`: `ed25519Verifier.verify(digest, ...)` ký trên digest tự tính trong lúc tải, không phải nội dung file).

`app/core/internal/update/signed_provider.go`: `WithSignature(provider, repo)` bọc provider GitHub hiện có — sau khi `Check()` tìm thấy release mới, tải thêm sidecar `<tên-asset>.sig` qua URL public `https://github.com/<repo>/releases/download/<tag>/<asset>.sig` (không cần GitHub API/token — asset release public tải trực tiếp được), gán vào `Release.Verification{SignatureAlgo: "ed25519", Signature}`. Hàm tải là package-var `fetchSigBytes`, swap được trong test để không gọi mạng thật.

`update.Config(repo, currentVersion, publicKeyHex)` (mở rộng từ `U-04`): decode `publicKeyHex` (rỗng → bỏ qua, updater vẫn chạy không bắt buộc chữ ký — build dev không ldflags), set `updater.Config.PublicKey`, dùng `WithSignature(...)` làm provider. `main.go` thêm `var updaterPublicKeyHex` (ldflags-injectable giống `version` ở `U-01`).

**Quy ước mới**: chỉ gán `Verification.Signature`/`SignatureAlgo`, không gán `Verification.Digest` — khi `Digest` rỗng, `runVerification` nội bộ của framework bỏ qua bước so khớp digest riêng và chỉ verify chữ ký trên digest tự tính lúc tải; không cần tự dựng thêm cơ chế checksum sidecar (`ChecksumAsset` của provider GitHub) cho hạng mục này.

Workflow `.github/workflows/release.yml` (mở rộng từ `U-03`): 3 job build nhúng `secrets.UPDATER_PUBLIC_KEY` qua ldflags; job `release` thêm bước `go run ./cmd/sign-release <binary>` cho cả 3 platform (dùng `secrets.UPDATER_PRIVATE_KEY`), đính kèm 3 file `.sig` cùng binary vào `gh release create`. Thiếu `UPDATER_PRIVATE_KEY` → CLI thoát lỗi rõ ràng, dừng job — không âm thầm publish release không ký. Secret thật do chủ repo tự tạo (sinh bằng `go run ./cmd/sign-release -genkey`), chưa tạo trong phiên thi công (xem `docs/release.md` mục "Bước một-lần").

Chưa có: UI hiển thị trạng thái xác thực cho người dùng cuối, xoay vòng khoá tự động.

## IPC `CheckForUpdate()` + event `UPDATE_AVAILABLE` (từ `U-06`)

`App.CheckForUpdate()` (`app/core/app.go`) là method IPC đầu tiên nối FE với `app.Updater` (`U-04`/`U-05`): gọi `a.app.Updater.Check(ctx)`, map kết quả qua hàm thuần `mapUpdateCheck(rel, err) (types.UpdateCheckResult, shouldEmit bool, error)` ở `app/core/update.go` — tách khỏi `App`/`*application.App` để test không cần dựng updater thật. `DownloadURL` lấy từ `rel.Metadata["github.asset.url"]` (field do provider GitHub của `app.Updater` tự set, đã xác nhận khi đọc source ở `U-04`). Khi có bản mới (`shouldEmit=true`), `CheckForUpdate()` emit `events.UpdateAvailable` với cùng payload `UpdateCheckResult` vừa trả cho caller.

**Quy ước mới**: khi một IPC method cần logic map/quyết định phức tạp từ một dependency khó mock (ở đây là `*updater.Updater` cần `*application.App` thật), tách phần map thuần thành hàm riêng không phụ thuộc `App`/`application.App` (ví dụ `mapUpdateCheck`) để unit test trực tiếp, giữ method trên `App` chỉ gọi dependency rồi chuyển tiếp cho hàm thuần đó.

Hợp đồng: `types.UpdateCheckResult{Available, Version, DownloadURL}` ↔ `types.ts` cùng field (camelCase); `events.UpdateAvailable = "update:available"` ↔ `events.ts` `UPDATE_AVAILABLE`. Bind qua `wails3 generate bindings -f "-tags gtk3" -ts -i -d "../ui/bindings"` (chạy từ `app/core`) — output phải trỏ `-d "../ui/bindings"` tường minh, mặc định CLI sinh nhầm vào `app/core/frontend/bindings` nếu không truyền `-d`.

Chưa có: UI hiển thị thông báo khi FE nhận `UPDATE_AVAILABLE`, polling định kỳ tự động gọi `CheckForUpdate()`.

## Banner thông báo cập nhật (FE, từ `U-07`)

`app/ui/src/composables/useAppUpdate.ts` — singleton giống `useConversationHistory` (module-level ref, không Pinia): `checkForUpdate()` gọi binding `CheckForUpdate()` (nuốt lỗi mạng/máy chủ bằng try/catch, không hiện banner khi lỗi), `Events.On(UPDATE_AVAILABLE)` set `updateInfo` khi Core chủ động emit. `dismissed` không lưu bền (localStorage/SQLite) — reset mỗi lần app khởi động (module nạp lại), đúng giả định "chỉ trong phiên hiện tại".

`AppShell.vue` gọi `checkForUpdate()` trong `onMounted` (cùng lúc với `loadHistory` của `R-15`) và render `<sora-update-banner>` ở `<main>` khi `updateInfo && !dismissed` — banner nằm ở cấp khung ứng dụng nên thấy được dù đang ở view nào (`HoiDapView`/`CaiDatView`).

`sora-update-banner` (component mới, không có mẫu sẵn trong `Components.dc.html`) chỉ chứa layout + text, 2 hành động ("Mở link tải", đóng) đều dùng lại `SoraButton` có sẵn — không style nút riêng. Mở link tải bằng `window.open(url, '_blank')` thẳng, không qua API Wails riêng.

**Quy ước mới**: test cho component/composable mới đụng tới `AppShell` (một singleton khác, như `U-07`'s `useAppUpdate`) phải thêm mock function + `resetXxx()` vào `AppShell.spec.ts`'s `beforeEach`, theo đúng mẫu đã có cho `resetConversationHistory`.

Chưa có: tự động tải/cài đặt, polling định kỳ, nhớ "đã đóng" qua các lần mở app khác nhau.

## Component `sora-markdown-preview` dùng chung (từ `V-01`)

Tách logic render markdown của `renderMarkdown()` (`HoiDapView.vue`, `R-08`: `DOMPurify.sanitize(marked.parse(content, { async: false }))`) thành component dùng chung `app/ui/src/components/sora-markdown-preview/`: prop `source: string`, tự parse+sanitize nội bộ qua computed, render bằng `v-html`. Không thêm dependency — tái dùng đúng cặp `marked`+`dompurify` đã có trong `package.json` từ `R-08`.

**Quy ước mới**: `HoiDapView.vue` CHƯA đổi sang dùng component này ở `V-01` — việc thay khối hiển thị hiện có bằng `sora-markdown-preview` là phạm vi của `V-02` (phụ thuộc `V-01`). `V-01` chỉ tạo component độc lập, tự kiểm chứng qua unit test riêng (heading/bold/list/table + sanitize script/onerror), chưa chạm `HoiDapView.vue`.

## Khối markdown file đã chuyển đổi dùng `sora-markdown-preview` (từ `V-02`)

`HoiDapView.vue`'s khối `m.markdownFile` (D-05, "xem nội dung file dạng markdown") đã đổi từ `<pre>{{ content }}</pre>` sang `<sora-markdown-preview :source="content" />` (`V-01`). Bỏ `white-space: pre-wrap` khỏi `.sora-hoi-dap__markdown-block` — quy tắc đó chỉ đúng khi nội dung là text node thô, không còn phù hợp khi nội dung là HTML đã render.

**Quy ước mới**: nhánh câu trả lời AI thường (`role === 'assistant'`, `v-html="renderMarkdown(...)"`, R-08) **chưa** đổi sang dùng `sora-markdown-preview` — vẫn giữ `renderMarkdown()` riêng trong `HoiDapView.vue`. Hai nơi này tạm thời còn trùng logic (cùng `marked`+`DOMPurify`); việc hợp nhất không nằm trong phạm vi `V-02`, cân nhắc ở hạng mục sau nếu cần giảm trùng lặp.

## Toggle preview/mã nguồn trên khối markdown file (từ `V-03`)

Khối `markdownFile` (`V-02`) thêm toggle 2 lựa chọn (`sora-tabs`, không tạo component mới) để chuyển giữa "Preview" (đã render qua `sora-markdown-preview`) và "Mã nguồn" (`<pre>` text thô, có class `--source` giữ `white-space: pre-wrap`).

## Nút tải file .md cho mọi khối markdown (từ `V-04`, bugfix)

**Bug phát hiện**: nút "Tải file .md" (`V-02`) chỉ gắn theo khối `m.markdownFile` (nguồn từ file đã convert, `D-05`), gọi `ExportMarkdownFile(fileID, name)` lấy lại nội dung qua `GetOrConvert(fileID)`. Câu trả lời do LLM tự sinh nội dung markdown theo yêu cầu chat (nhánh `role === 'assistant'`, `v-html="renderMarkdown(...)"`, `R-08`) không có `fileID` nào trong DB nên không có nút tải — người dùng không có cách lưy file `.md` AI vừa tạo ra.

**Sửa**:

- BE: thêm `App.ExportMarkdownContent(content, defaultName string) error` (`app/core/app.go`) — cùng pattern `ExportMarkdownFile` (mở `Dialog.SaveFileWithOptions`, ghi qua `writeMarkdownToPath` dùng chung) nhưng nhận thẳng `content`, không gọi `GetOrConvert`/không cần `fileID`.
- FE (`HoiDapView.vue`): thêm `looksLikeMarkdown(content): boolean` (regex heading `^#{1,6} `/bảng `|...|`/danh sách `- `, `1. `/in đậm `**...**`) để quyết định có "đủ là markdown" hay không — tránh hiện nút tải ở mọi câu trả lời text thuần; thêm `downloadMarkdownContent(content)` gọi `ExportMarkdownContent` với tên mặc định cố định (`cau-tra-loi.md`). Nút chỉ hiện khi `looksLikeMarkdown(m.content)` **và** không phải đang stream dở (`!(sending && i === messages.length - 1)`, cùng điều kiện dùng cho nút "Xem chỉ số nổi bật").
- LLM thường mở đầu câu trả lời bằng lời dẫn chat ("Tuyệt vời! Dưới đây là...") trước nội dung thật, ngăn cách bằng 1 dòng gạch ngang markdown (`---`/`***`/`___`). `downloadMarkdownContent` gọi `stripChatPreamble(content)` trước khi xuất file — cắt bỏ phần trước dòng gạch ngang đầu tiên (nếu có), giữ nguyên nội dung nếu không tìm thấy dòng gạch ngang nào.
- Nhánh `markdownFile`/`crawledPage` không đổi — `ExportMarkdownFile` vẫn dùng theo `fileID` như cũ, hai luồng tải song song tồn tại (khác input: `fileID` vs `content` trực tiếp).

**Quy ước mới**: khi cần "tải nội dung markdown bất kỳ ra file" mà không có bản ghi file trong DB, dùng `ExportMarkdownContent(content, defaultName)` — không ép mọi trường hợp phải đi qua `fileID`/`GetOrConvert`.

## File chip gọn + panel bên phải cho nội dung markdown (từ `V-05`)

Trước `V-05`, 2 nguồn nội dung markdown trong chat đều hiện toàn bộ nội dung ngay trong bong bóng — nội dung dài chiếm hết khung chat: khối `m.markdownFile` (nội dung file `.md` đã convert, `V-02`/`V-03`) và câu trả lời AI tự sinh markdown không qua file (`V-04`). `V-05` đổi **cả hai** thành: bong bóng chat chỉ còn 1 **file chip bấm được** (`sora-file-chip`, `removable="false"`, bọc trong `<button class="sora-hoi-dap__file-chip-trigger">`) + nút "Tải file .md" như cũ; nội dung đầy đủ (`sora-tabs`/`sora-markdown-preview`/`<pre>`, y hệt trước) chuyển vào panel bên phải. Với nhánh AI tự sinh, chip dùng tên file do BE báo qua `m.generatedFile.name` (`V-06`) và panel hiện nội dung đã `stripChatPreamble` (bỏ câu dẫn chat, giữ nguyên quy ước tải file của `V-04`).

**Lịch sử (đã thay thế bởi `V-06`)**: bản đầu `V-05` từng dùng heuristic `looksLikeMarkdown` (dò cú pháp `##`/`**`/danh sách trong câu trả lời — hiện chip tràn lan vì hầu hết câu trả lời AI đều có ít nhiều cú pháp này), rồi `precedingUserWantsMarkdownFile` (dò từ khoá `.md`/`markdown` trong câu hỏi liền trước — vẫn sai khi người dùng diễn đạt khác). Cả hai heuristic FE này đã bị xoá hẳn, xem mục "Chỉ báo file kết quả từ BE" bên dưới.

**Panel xem file** (`filePanelIndex = ref<number | null>(null)` cục bộ trong `HoiDapView.vue`, index trong `messages` của khối đang mở — `markdownFile` hoặc AI tự sinh, `null` = đóng), dùng 1 `<aside class="sora-hoi-dap__insight">` (điều kiện `v-if="filePanelIndex !== null"`). `filePanelTitle()`/`filePanelContent()` đọc `messages[filePanelIndex]`: có `markdownFile` thì lấy tên/nội dung file đó, không thì coi là AI tự sinh (`m.generatedFile?.name` + `stripChatPreamble(m.content)`). Trước `RM-01`, panel này còn dùng chung với "Chỉ số nổi bật" (`insightVisible || filePanelIndex !== null`, `openFilePanel` gọi `hideInsight()`) — sau khi gỡ tính năng đó, điều kiện rút gọn còn đúng 1 nhánh như trên.

**Quy ước mới**: khi cần thêm 1 loại nội dung nữa mở ở panel bên phải, mở rộng theo pattern này (1 state `ref` riêng cho loại đó + đưa về `null`/`false` ở các hàm mở panel khác) thay vì tạo thêm `<aside>` mới — tránh 2 panel cùng chiếm không gian hoặc chồng lên nhau. `crawledPage` (K-06) **chưa** áp dụng pattern này — vẫn hiện đầy đủ trực tiếp trong bong bóng, ngoài phạm vi `V-05`.

**Quy ước mới**: trạng thái toggle lưu trong `Record<number, string>` theo **index trong mảng `messages`**, không theo `message.id` — vì các message sinh ra từ nhánh "xem markdown" cục bộ trong `useChat.ts` luôn có `id = 0` (không lưu vào lịch sử hội thoại qua DB), nên dùng `id` làm key sẽ khiến nhiều khối markdown trong cùng phiên chia sẻ nhầm cùng một trạng thái toggle.

## Chỉ báo file kết quả từ BE thay heuristic đoán ý định ở FE (từ `V-06`)

`V-05` ban đầu để FE tự đoán khi nào hiện file chip cho câu trả lời AI tự sinh (không qua `markdownFile`) — lần lượt qua 2 heuristic đều sai nhiều (xem "Lịch sử" ở mục trên). `V-06` chuyển quyết định này sang BE, dựa vào chính AI tự báo hiệu: khi AI **cố ý** tạo nội dung dạng file kết quả, nó kết thúc câu trả lời bằng đúng 1 dòng chỉ báo `<!--sora-file:ten-file.md-->` — BE nhận diện, tách khỏi nội dung, báo cho FE qua trường mới trong hợp đồng IPC.

**BE (`app/core/app.go`, hàm `SendMessage`)**:
- Hằng `fileMarkerInstruction` — hướng dẫn AI về cú pháp chỉ báo, chỉ dùng khi người dùng thật sự yêu cầu xuất file. Luôn được chèn làm **system message thứ hai** trong `chatHistory` (sau `systemMsg` — nội dung `system_prompt` tuỳ chỉnh của người dùng, `S-06` — nếu có), **độc lập hoàn toàn với việc người dùng có tự chỉnh `system_prompt` hay không**: kể cả `system_prompt` rỗng, `fileMarkerInstruction` vẫn luôn có mặt (là system message đầu tiên và duy nhất trong trường hợp đó). Đây là điểm khác biệt quan trọng so với hành vi `S-06` gốc (trước `V-06`: `system_prompt` rỗng → hoàn toàn không có system message nào).
- `fileMarkerRe` + hàm `extractGeneratedFile(content) (clean, fileName, ok)`: regex `(?s)\n*<!--sora-file:([^\n>]+)-->\s*$` khớp đúng **cuối chuỗi** (chỉ báo giữa chừng nội dung không được tính, tránh cắt nhầm) — bắt tên file, tự thêm đuôi `.md` nếu thiếu, tên rỗng thì coi là không hợp lệ.
- `SendMessage` gọi `extractGeneratedFile(result.Content)` ngay sau khi nhận response LLM, lưu `clean` (không còn chỉ báo) vào DB qua `SaveMessage`, dùng `clean` để ước lượng token (không phải `result.Content` thô), và gắn `*types.GeneratedFile{Name}` vào `ChatReply.GeneratedFile` (`omitempty`) khi có chỉ báo hợp lệ.

**FE**: `useChat.ts` gắn `generatedFile: reply.generatedFile ?? undefined` vào `ChatMessage` (giống cách gắn `crawledPage`). `HoiDapView.vue` bỏ hẳn các heuristic cũ — điều kiện hiện chip nhánh AI tự sinh đổi thành `m.generatedFile` (có/không), chip và nút tải dùng `m.generatedFile.name` làm tên file thay vì tên cố định hay đoán theo câu hỏi.

**Quy ước mới**: khi cần AI tự báo hiệu một loại kết quả đặc biệt khác (không chỉ file `.md`), lặp lại đúng pattern này — 1 chỉ báo cố định ở cuối response (comment HTML, không hiện khi render), 1 hàm `extractXxx` ở BE tách trước khi lưu, 1 field mới `omitempty` trong `ChatReply` — thay vì để FE đoán qua nội dung câu trả lời hay câu hỏi.

## Package `internal/webcrawl` — nhận diện URL trong câu hỏi (từ `K-01`)

Khởi tạo package mới `internal/webcrawl` (làn `K` — Crawl URL trong `docs/lo-trinh-v2.md`). `ExtractURL(text string) (string, bool)` tìm URL `http(s)://` đầu tiên trong một chuỗi (regex `https?://[^\s<>"']+`), rồi trim các dấu câu/ngoặc bao quanh thường dính vào cuối URL khi gõ trong câu (`.,;:!?)]}'"`). Chỉ xử lý 1 URL đầu tiên — nhiều URL trong cùng câu hỏi ngoài phạm vi `K-01`. Không thêm field/event mới trong `types.go`/`events.go` — hàm dùng nội bộ BE, sẽ gọi ở `K-05` khi ghép vào `SendMessage`.

## Fetcher HTTP chặn SSRF trong `internal/webcrawl` (từ `K-02`)

`Fetch(ctx, rawURL) (FetchResult, error)` tải nội dung HTML thô của một URL người dùng dán vào chat. Vì đây là app desktop chạy trên máy người dùng và URL là dữ liệu không tin cậy, bắt buộc chặn SSRF: chỉ cho scheme `http`/`https`, timeout 10s, giới hạn body 5MB (`io.LimitReader`), và quan trọng nhất — `http.Transport.DialContext` tuỳ chỉnh (`safeDialContext`) tự resolve DNS rồi chặn IP loopback/private/link-local/unspecified **trước khi dial**, dial thẳng theo IP đã kiểm tra (không resolve lại theo hostname) để tránh DNS rebinding. Vì `DialContext` nằm ở `Transport` (không phải chỉ check 1 lần ở `Fetch`), nó tự áp dụng lại cho mọi request kể cả sau redirect — không cần code riêng cho trường hợp redirect.

**Quy ước test cho pattern này**: `httptest.Server` luôn bind ở `127.0.0.1` (loopback), nên gọi `Fetch` qua client SSRF-guard thật với URL của `httptest.Server` chính là cách test "chặn SSRF" tự nhiên nhất (không cần mock riêng). Để test các hành vi khác (đọc nội dung, giới hạn kích thước) cần dùng `httptest.Server`, phải tạm thay package-level `var fetchClient` bằng client không có `safeDialContext` trong lúc test đó (xem `withPlainClient` trong `fetch_test.go`).

### Set `User-Agent` giống trình duyệt thật (từ `K-07`) — fix crawl bị chặn 403

`Fetch` ban đầu không set header gì, nên Go gửi `User-Agent: Go-http-client/1.1` mặc định — **đã xác nhận thực tế** nhiều site (Wikipedia, ...) chặn thẳng request này bằng `403`, dù không có logic chống bot nào phức tạp khác (đây là nguyên nhân chính khiến người dùng thấy "crawl không hoạt động"). `K-07` thêm 3 header cố định trước khi gọi `fetchClient.Do(req)`: `User-Agent` (chuỗi Chrome/Windows bản mới), `Accept` (ưu tiên HTML), `Accept-Language`. Khai báo hằng số package-level (`userAgent`, `acceptHeader`, `acceptLanguage`) — không cấu hình được qua setting vì không ai cần đổi UA runtime.

Research cách ChatGPT browsing/Perplexity/Readwise-Pocket xử lý "fetch 1 trang do người dùng dán link" (không phải crawler lập chỉ mục hàng loạt): UA giống trình duyệt thật giải quyết phần lớn case chặn bot; site vẫn chặn sau khi đổi UA (Cloudflare challenge, chặn theo IP) thì chấp nhận thua, nằm ngoài phạm vi `K-07`; không cần check `robots.txt` cho use-case này.

## Extractor HTML → Markdown trong `internal/webcrawl` (từ `K-03`, nâng cấp chọn root ở `K-09`)

`ExtractMarkdown(htmlSrc) (title, markdown, err)` dùng `golang.org/x/net/html` (đã có trong `go.mod`, `go mod tidy` promote từ indirect lên direct khi import trực tiếp — không thêm dependency mới) để parse DOM, trích tiêu đề (`<title>`) và nội dung chính. Duyệt đệ quy bỏ hẳn subtree `script`/`style`/`nav`/`footer`; `h1`-`h6`/`p`/`ul`/`ol` sinh block Markdown cơ bản, các thẻ khác chỉ đệ quy xuống con (không tự sinh block).

**Lưu ý khi test**: `golang.org/x/net/html.Parse` rất lenient, hầu như không bao giờ trả lỗi thật với input hỏng — nhánh lỗi của `ExtractMarkdown` chỉ đảm bảo bằng thiết kế (bọc `fmt.Errorf`, không panic), khó demo bằng test thật.

**Chọn vùng nội dung chính (`pickContentRoot`, từ `K-09`, công thức điểm sửa lại ở `K3-02`)**: ban đầu (`K-03`) chỉ tìm cứng thẻ đầu tiên khớp `main`→`article`→`body` — dễ bị đánh lừa nếu `article` đầu tiên tìm thấy lại là sidebar/nav dạng danh sách link. `K-09` thay bằng heuristic chấm điểm kiểu Readability (đơn giản hoá, không phải port đầy đủ Readability.js): `collectCandidates` gom mọi node tag `article`/`main`/`div`/`section` (bỏ qua subtree `skippedTags`); `contentScoreText(n)` duyệt đệ quy subtree tính `textLen` (tổng độ dài text của `p`/`li`/`h1`-`h6`) và `linkLen` (tổng độ dài text trong `a`); điểm mỗi candidate = `textLen - linkLen`. Một sidebar dạng `<article><ul><li><a>...</a></li></ul></article>` có text vừa tính vào `textLen` (qua `li`) vừa tính vào `linkLen` (qua `a`, bằng nhau tuyệt đối vì không có text nào ngoài `a`) nên điểm luôn bằng 0, trong khi `div` chứa đoạn văn thật điểm dương — candidate điểm cao nhất thắng, fallback `<body>` (qua `findFirst`, không phải candidate được chấm điểm) nếu không candidate nào điểm dương.

**Vì sao công thức ban đầu là `2*linkLen` nhưng đổi thành `linkLen` ở `K3-02`**: bug report thật (xem mục dưới) cho thấy hệ số `2x` quá nặng với trang tutorial/doc có nhiều link chéo *hợp lệ* ngay trong nội dung chính (vd "Try it Yourself" của w3schools) — nội dung thật bị phạt nặng tới mức thua một khối quảng cáo ngắn không link. Giảm xuống `1x` thì nội dung thật thắng, nhưng phát sinh vấn đề mới: bỏ `"body"` ra khỏi `candidateTags` cũng là một phần của fix — xem chi tiết ngay bên dưới (`K3-02`), đừng chỉ đọc đoạn này mà tưởng `body` vẫn được chấm điểm như candidate.

## Cache crawl theo URL + TTL trong `internal/webcrawl` (từ `K-04`)

Migration `0009_web_pages.sql`: bảng `web_pages(url PK, title, md_content, fetched_at)`. `Repository.GetOrCrawl(url, ttl, crawl func() (string, string, error)) (title, md, err)` tái dùng đúng pattern callback-based cache-or-compute của `internal/files.Repository.GetOrConvert` (D-04): đọc cache trước, còn trong `ttl` (so `nowFunc().Sub(fetchedAt)`) thì trả thẳng, hết hạn hoặc chưa có thì gọi `crawl()` rồi `INSERT OR REPLACE`. Dùng lại `var nowFunc = time.Now` (test-swappable qua gán trực tiếp trong test cùng package) — quy ước chuẩn của dự án để test logic phụ thuộc thời gian mà không cần sleep thật. `fetched_at` lưu dạng `time.RFC3339` qua `nowFunc().Format(...)` (ghi tường minh trong code, không dựa vào `datetime('now')` của SQLite) để đọc lại chính xác bằng `time.Parse` ở phía Go.

## Ghép crawl URL vào SendMessage (từ `K-05`)

`SendMessage` (`app.go`) thêm nhánh độc lập với `fileContextMsgs`: `webcrawl.ExtractURL(content)` phát hiện URL trong câu hỏi, `buildURLContextMessages` gọi `a.webcrawl.GetOrCrawl` (cache K-04, TTL `6*time.Hour`) với callback `crawlURL` (package-level var, swap trong test để tránh mock mạng/SSRF thật — cùng pattern `fetchClient` ở `K-02`). Nội dung trang bọc qua `analysis.BuildReferenceBlock` (A-07) y hệt cách file ngữ cảnh được bọc — tái dùng nguyên hàm, không sửa làn `A`. Lỗi crawl (timeout/SSRF/HTTP lỗi) làm `SendMessage` trả lỗi ngay, không gọi LLM — giống hành vi lỗi đã có của `buildFileContextMessages`/`X-02`. `urlContextMsgs` ghép vào `chatHistory` sau `fileContextMsgs`, cho phép câu hỏi có cả URL và file chọn sẵn cùng lúc, không nguồn nào loại trừ nguồn kia.

### Xác nhận `ExtractURL` đã đúng với URL giữa câu tiếng Việt (từ `K3-01`)

Bug report thực tế (trace qua `logs/llm.log`): hỏi `"Bạn có truy cập được trang https://www.w3schools.com/html/ không?"` model trả lời như chưa hề crawl. `K3-01` viết test tái hiện đúng nguyên văn câu này cộng vài case biên (query string trước dấu `?` kết câu, email không bị nhận nhầm) — **tất cả pass ngay, không sửa `detect.go`**. Kết luận: `ExtractURL` không phải nguyên nhân — nghi vấn chuyển sang bước fetch/extract thật của `w3schools.com` và điều tra tiếp ở `K3-02`.

### Root cause thật + fix: `pickContentRoot` chọn sai vùng nội dung trên trang nhiều link chéo (từ `K3-02`)

Fetch thật `https://www.w3schools.com/html/` qua `Fetch`/`ExtractMarkdown` (môi trường implement có mạng ra ngoài) xác nhận: **HTTP 200, không bị chặn**, **vượt ngưỡng `K-08`** (452 ký tự, trên 200) — nên không có lỗi nào được báo, nhưng nội dung trích ra là khối quảng cáo "Tạo tài khoản W3Schools" (`div.ws-hide-on-logged-in`, điểm `394`) thay vì bài học HTML thật (`div#main`, 1599 ký tự text nhưng 742 ký tự nằm trong các link "Try it Yourself"/link bài liên quan — với công thức cũ `2*linkLen` chỉ còn điểm `115`, thua khối quảng cáo). Đây là **gốc rễ thật** của bug người dùng gặp: model nhận ngữ cảnh vô nghĩa (nội dung quảng cáo) nên trả lời như không biết gì về trang.

Fix 2 phần trong `pickContentRoot`/`contentScoreText`:

1. Giảm hệ số phạt link từ `2*linkLen` xuống `linkLen` (1x) — nội dung thật của trang tutorial/doc có nhiều link chéo hợp lệ không còn bị phạt quá tay.
2. **Bỏ `"body"` khỏi `candidateTags`** — phát sinh khi chạy test sau bước 1: với công thức nhẹ hơn, `body` (luôn là superset mọi candidate khác, cộng dồn toàn bộ `textLen`/`linkLen` của trang) dễ hoà điểm hoặc thắng một candidate con cụ thể chỉ vì cộng thêm nội dung không liên quan (quảng cáo, sidebar điểm ~0) vào tổng — việc dùng `body` làm fallback cuối (qua `findFirst`, không qua chấm điểm) đã đủ xử lý trường hợp không có candidate nào điểm dương, không cần nó tham gia so điểm.

Xác nhận lại bằng fetch thật sau khi sửa: nội dung trích ra đúng là bài học HTML ("Learning by Examples", "Try it Yourself", "HTML Examples"...), không còn quảng cáo. Test mới `TestExtractMarkdown_NoiDungThatNhieuLinkCheo` tái hiện tình huống lỗi (khối nội dung dài nhiều link chéo vs. khối quảng cáo ngắn không link); toàn bộ test cũ của `K-09` (gồm `TestExtractMarkdown_KhongBiSidebarDanhLua`) vẫn pass không hồi quy.

Hướng điều tra tiếp theo (chưa làm): `K3-04` (unwrap JSON lồng khi model tự bọc 2 lớp) — xem `K3-03` ngay dưới đây để biết vì sao đường xử lý lỗi crawl **không** còn nằm trong danh sách cần điều tra.

### Xác nhận đường xử lý lỗi `SendMessage` đã đúng từ trước, không bị im lặng (từ `K3-03`)

Giả thuyết ban đầu của lane `K3` ("lỗi crawl bị nuốt im lặng, khiến model tự bịa câu trả lời") **sai** — `K3-02` đã cho thấy nguyên nhân thật là chọn sai nội dung (crawl không hề lỗi), không phải lỗi bị nuốt. `K3-03` xác nhận lại bằng test (không sửa code chính, chỉ lấp lỗ hổng coverage thật tìm được):

- **BE** (`K-05`): `buildURLContextMessages` bọc lỗi crawl bằng `fmt.Errorf("lấy nội dung trang %q thất bại: %w", ...)`, `SendMessage` trả lỗi ngay, không gọi LLM — đã có test `TestSendMessageWithURL_CrawlLoi_TraLoiRoRang` từ lúc làm `K-05`. `K3-03` phát hiện tổ hợp **chưa có test**: câu hỏi vừa có URL lỗi vừa có file đính kèm hợp lệ — thêm `TestSendMessageWithURLLoiVaFile_KhongAmThamBoQua` xác nhận lỗi crawl vẫn chặn toàn bộ `SendMessage`, không âm thầm bỏ qua URL để trả lời chỉ dựa vào file.
- **FE** (`X-02`): `useChat.ts` bắt mọi lỗi IPC (gồm lỗi crawl) vào `error`/`errorKind` qua đúng 1 nhánh `catch` chung (dòng 153-156), không có xử lý riêng/loại trừ nào cho lỗi crawl; `HoiDapView.vue` (dòng 344-349) truyền `:message="chatError"` (nội dung lỗi thật) vào `sora-chat-error-card`, không phải message mặc định của component. Thêm test `useChat.spec.ts` mô phỏng đúng dạng message lỗi crawl thật — xác nhận hiển thị đúng.

**Kết luận**: không có code nào cần sửa cho `K3-03`.

`K3-05` xác nhận đúng dự đoán trên: FE đã đáp ứng từ trước, không cần viết UI mới. Khi `SendMessage` lỗi, `useChat.ts` xoá placeholder bong bóng trả lời đang chờ (`messages.value.splice`, không để lại bong bóng trả lời giả) rồi set `error`/`errorKind`; `sora-chat-error-card` render tách biệt khỏi danh sách `messages` nên không lẫn với luồng trả lời bình thường. Thêm 1 test xác nhận (`messages` chỉ còn đúng 1 message `role: user` sau lỗi crawl) — đóng lane `K3` (5/5 hạng mục), không sửa code sản phẩm.

## Báo lỗi rõ ràng khi crawl trang không đủ nội dung (từ `K-08`)

`crawlURL` (`app.go`) tách phần trích + kiểm ngưỡng ra hàm riêng `extractCrawledMarkdown(htmlBody []byte)` (test được bằng HTML mẫu, không cần network — khác `crawlURL` vốn chỉ test được qua `withCrawlURL` swap toàn bộ hàm, không chạm logic trích thật). Sau `webcrawl.ExtractMarkdown`, nếu `len(md) < minCrawledContentLen` (200 ký tự, hằng số không cấu hình) → trả lỗi `"trang này cần JavaScript để hiển thị nội dung, không crawl được"` thay vì coi là thành công với nội dung gần rỗng. Lỗi này tự động được `GetOrCrawl` không cache (hành vi có sẵn từ `K-04`) và tự động hiển thị cho người dùng qua `buildURLContextMessages`/`SendMessage` (hành vi có sẵn từ `K-05`) — không cần sửa gì ở 2 chỗ đó, chỉ cần `crawlURL` trả `err != nil` đúng lúc.

Giải quyết trường hợp SPA (React/Vue render nội dung bằng JS, HTML thô chỉ có khung `<div id="root"></div>`) — không render JS thật (ngoài phạm vi, cần headless browser, xem mục 7d `docs/lo-trinh-v2.md`), chỉ phát hiện và báo lỗi thay vì âm thầm đẩy context gần rỗng vào prompt.

## Hiện khối nội dung đã crawl trong Hỏi đáp (từ `K-06`)

Mở rộng tối thiểu hợp đồng `ChatReply` (BE `pkg/types/types.go` ↔ FE `shared/types.ts`, đồng bộ qua `wails3 generate bindings`): thêm `CrawledPage{URL, Title, Content}` optional, do `SendMessage` gán khi câu hỏi có URL (K-05). FE (`useChat.ts`) gắn `crawledPage` vào `ChatMessage` khi nhận reply (`?? undefined` vì binding v3 gõ `T | null`, theo quy ước null-safety `W-03`). `HoiDapView.vue` hiện khối "Nội dung đã lấy từ `<url>`" tái dùng nguyên `sora-tabs`/`markdownViewMode(i)`/`sora-markdown-preview` đã có từ khối `markdownFile` (`V-02`/`V-03`) — một message không bao giờ có đồng thời cả hai nên dùng chung state theo index an toàn, không cần thêm biến/component mới.

## Icon khay hệ thống (system tray, từ `T-01`)

`internal/tray` dùng `github.com/energye/systray` (API callback-based: `item.Click(fn func())`, không phải channel). Tách `WireMenu(show, quit menuClicker, ctrl WindowController)` khỏi `systray.Run`/`AddMenuItem` thật qua 2 interface tối thiểu (`menuClicker{Click}`, `WindowController{Show, Quit}`) để test bằng mock, không cần icon tray/display thật (môi trường cloud chỉ Linux, không GUI — `wiki/pages/moi-truong-thi-cong.md`). `main.go` có `appWindowController` nối `WindowController` tới API Wails thật (`win.Restore()+Show()+Focus()`, `app.Quit()`), chạy `go tray.Run(...)` trong goroutine riêng (vì `systray.Run` blocking) trước `app.Run()`.

## Ẩn thay vì thoát khi đóng cửa sổ (từ `T-02`)

`internal/tray` thêm `HandleClosing(e closeCanceller, hide func())` (`closeCanceller{Cancel()}` — phần tối thiểu của `*application.WindowEvent`) — tách khỏi API Wails v3 thật để test bằng mock. `main.go` nối `win.OnWindowEvent(events.Common.WindowClosing, func(e *application.WindowEvent) { tray.HandleClosing(e, func() { win.Hide() }) })`: bấm X chặn đóng mặc định (`e.Cancel()`) và ẩn cửa sổ xuống khay thay vào đó. Nhánh "Thoát hẳn" (`T-01`, `appWindowController.Quit`) độc lập hoàn toàn với `WindowClosing` — không cần code/test riêng để đảm bảo nó vẫn thoát thật. Lưu ý: lộ trình ghi API theo Wails v2 (`OnBeforeClose`/`runtime.WindowHide`) nhưng dự án đã migrate v3 — dùng `OnWindowEvent`/`WindowEvent.Cancel()`/`WebviewWindow.Hide()` tương đương.

## Double-click icon tray cũng khôi phục cửa sổ (từ `T-03`)

Nối tiếp `T-01`: thêm `WireDoubleClick(ctrl WindowController) func(systray.IMenu)` trong `internal/tray/tray.go`, trả về closure gọi `ctrl.Show()` — cùng hành vi khôi phục với menu "Hiện ứng dụng" (không viết logic khôi phục riêng). `Run` gọi `systray.SetOnDClick(WireDoubleClick(ctrl))` (hàm package-level của `energye/systray`, khác `item.Click` theo method như menu). Test bằng mock `WindowController` giống `WireMenu` — không test `systray.SetOnDClick` thật (cần icon tray thật). "Không lỗi khi cửa sổ đã hiện sẵn" không cần thêm kiểm tra trạng thái: dựa vào `Restore()/Show()/Focus()` của Wails vốn an toàn khi gọi lại (đã đúng từ `T-01`).

## Theo dõi trạng thái ẩn/hiện cửa sổ để chuẩn bị gửi thông báo (từ `T-04`)

`App` (`app.go`) thêm field `windowHidden atomic.Bool` + `replyNotifier ReplyNotifier` (`ReplyNotifier func(conversationID int64, preview string)`). `SetWindowHidden(hidden bool)` được `main.go` gọi ở 2 chỗ: `appWindowController.Show()` (khôi phục → `false`) và hide callback của `tray.HandleClosing` (`win.Hide()` → `true`) — dùng chính `App` thật (`coreApp`, nay được giữ biến thay vì tạo ẩn danh trong `RegisterService`), không qua interface `WindowController` của `internal/tray` (hai cơ chế độc lập: một cái điều khiển cửa sổ Wails thật, một cái chỉ là cờ trạng thái trong business logic).

Trong `SendMessage`, ngay sau khi có `clean` (nội dung text cuối cùng, đã join từ blocks) và **trước** `emitChatStreamDone` — đảm bảo "đã hoàn tất hẳn, không phải đang stream dở" — gọi `a.notifyIfHidden(conversationID, clean)`: nếu `windowHidden` đang `true` và có `replyNotifier` (chưa nil) thì gọi nó với preview đã cắt ngắn (`previewText`, cắt theo rune để không vỡ UTF-8 đa byte, ngưỡng 120 rune + `"..."`). Đây là **callback Go thuần, không phải `a.app.Event.Emit`** (kênh đó phát cho FE qua IPC) — cùng nguyên tắc tối thiểu-hoá interface đã dùng cho `WindowController`/`closeCanceller` ở làn `T`, để `T-05` chỉ cần gọi `SetReplyNotifier(fn)` đăng ký hàm gửi OS notification thật, không cần sửa `SendMessage`.

## Gửi OS notification khi trả lời xong lúc cửa sổ ẩn (từ `T-05`)

`internal/notify` (gói mới): `Send(conversationID int64, title, message string) error` gọi thẳng `github.com/gen2brain/beeep` (`beeep.Notify`) — best-effort, lỗi bị bỏ qua (`main.go` chỉ `log.Printf`, không propagate — FR-002). `main.go` nối `coreApp.SetReplyNotifier(...)` (hạ tầng từ `T-04`) gọi `notify.Send` với preview đã cắt ngắn.

`notify.OnClick(ctrl WindowController, emitFocus func(conversationID int64)) func()` là logic thuần (cùng pattern `tray.WireMenu`/`WireDoubleClick`): trả về closure gọi `ctrl.Show()` rồi `emitFocus` với `conversationID` của lần `Send` gần nhất (biến `atomic.Int64` cấp package — *shortcut*: chỉ đúng khi có 1 notification đang chờ click, nhiều cái chồng nhau sẽ lấy nhầm ID mới nhất). `WindowController` ở đây là interface tối giản riêng của `internal/notify` (không import `internal/tray`), khớp `appWindowController` thật sẵn có.

**Giới hạn quan trọng, chưa làm**: `beeep.Notify` không có API click callback cross-platform (fire-and-forget). `OnClick` có logic đúng + unit test, nhưng **main.go chưa nối nó với một click thật** trên notification OS thật — cần API riêng từng nền tảng (D-Bus action trên Linux, Toast Activation COM trên Windows, `NSUserNotificationCenter` delegate macOS) và desktop thật để verify (một số desktop environment không kích hoạt action khi click thân thông báo) — không làm được trong môi trường cloud (cùng loại giới hạn đã chấp nhận ở `X-03`). Hệ quả: `events.FocusConversation`/`FOCUS_CONVERSATION` (payload `FocusConversationEvent{ConversationID}`) đã **chốt hợp đồng** cho `T-06` dùng (`(hđ)` trong bảng phụ thuộc), nhưng **chưa có nơi nào thật sự phát event này** — cần nối khi có máy thật.

## FE tự focus đúng hội thoại khi nhận FOCUS_CONVERSATION (từ `T-06`)

`useFocusConversation()` (`app/ui/src/composables/useFocusConversation.ts`) đăng ký `Events.On(FOCUS_CONVERSATION, ...)`, khi nhận gọi `openFromHistory(payload.conversationId)` — **tái dùng nguyên** cơ chế `pendingConversationId`/`pendingNonce` đã có từ `R-15` cho "Lịch sử hội thoại" (không tạo luồng mở hội thoại song song mới: `HoiDapView` đã watch sẵn `pendingNonce` để `loadConversation`), rồi `router.push('/hoi-dap')` nếu đang ở màn khác. Gọi trong `AppShell.vue` (mounted toàn cục, cùng vị trí với `useConversationHistory`/`useAppUpdate`) để đúng FR "lắng nghe suốt vòng đời ứng dụng, không phụ thuộc màn đang mở".

Vì `T-05` chưa nối `OnClick` với một click thật trên OS notification (xem mục `T-05` ở trên), `FOCUS_CONVERSATION` hiện **chưa có nơi nào phát thật** ngoài test — `useFocusConversation` đã sẵn sàng và sẽ tự chạy đúng ngay khi `T-05` nối xong click thật, không cần sửa gì thêm ở composable này.

## Tuỳ chọn bật/tắt thông báo trong Cài đặt (từ `T-07`, khép làn `T`)

`notifyIfHidden` (`app.go`, từ `T-04`) thêm 1 điều kiện: `a.settings.Get("notifications_enabled") == "false"` → bỏ qua, không gọi `replyNotifier`. Không có IPC/method mới — tái dùng thẳng `GetSetting`/`SaveSetting` generic đã có từ `S-06` (key `notifications_enabled`, giá trị chuỗi `"true"`/`"false"`; thiếu/rỗng = bật, theo đúng pattern settings hiện có, không cần bảng hay cơ chế lưu riêng).

FE: `useNotificationSettings()` (`app/ui/src/composables/useNotificationSettings.ts`) — `enabled`/`refresh()`/`setEnabled(value)`, cùng khuôn với `usePromptSettings` (`S-06`). Checkbox nối vào tab "Prompt & Instruction" của `CaiDatView.vue` (không có tab nào khác phù hợp hơn cho 1 tuỳ chọn đơn, không tạo tab mới); tự lưu ngay khi đổi, không qua nút "Lưu thay đổi" chung của tab.

Dự án vẫn chưa có component `sora-toggle` tái dùng được — dùng checkbox gốc `<input type="checkbox">` + class `sora-cai-dat__toggle`. Nếu sau này có nhiều chỗ cần toggle, nên trích thành component `sora-*` riêng thay vì lặp lại pattern này.

Với `T-07`, làn `T` đã **hoàn tất toàn bộ `T-01`→`T-07`**. Giới hạn nền tảng ở `T-05` (click thật trên OS notification chưa nối — cần máy có desktop thật để verify, không khả thi trong container cloud) **vẫn còn nguyên** dù làn đã xong theo nghĩa mọi hạng mục lộ trình đã implement+test — đây là giới hạn môi trường đã chấp nhận, không phải việc còn thiếu của `T-07`.

## Log request/response gửi LLM (từ `L-01`)

`internal/llm/logger.go` ghi lại mọi lần gọi `Chat`/`ChatStream` ra 1 file JSON Lines (`logs/llm.log`, cạnh `app.db` trong thư mục config người dùng), phục vụ debug khi model không tuân prompt hay provider lỗi — vấn đề thực tế gặp khi thi công `V-06` (phải soi network inspector của LM Studio để biết request thật gửi đi là gì).

- `SetLogDir(dir string) error`: mở (tạo nếu chưa có) file `llm.log` append, lưu `*os.File` package-level; `ServiceStartup` (`app.go`) gọi 1 lần lúc khởi động, cạnh `appStorageDir()`. Chưa gọi `SetLogDir` → `logExchange` là no-op, không lỗi (test khác trong package không cần quan tâm log).
- `logExchange(baseURL, model string, messages []ChatMessage, content string, usageTokens int64, callErr error)`: ghi 1 dòng JSON (`time`, `baseUrl`, `model`, `messages`, `content`, `usageTokens`, `error` nếu có). `sync.Mutex` bảo vệ ghi file khi nhiều goroutine gọi LLM đồng thời.
- **Quy ước mới**: `Chat`/`ChatStream` dùng **named return + 1 `defer`** gọi `logExchange` duy nhất ở đầu hàm, thay vì sửa từng điểm `return` (hàm có 7-9 điểm return rải rác theo từng loại lỗi HTTP/parse) — Go gán giá trị trả về vào biến named trước khi chạy defer, nên `return ChatResult{...}, err` ở bất kỳ đâu trong thân hàm vẫn được `defer` thấy đúng giá trị cuối cùng. Áp dụng pattern này khi cần log/cleanup bất kể nhánh return nào của một hàm có nhiều điểm thoát, thay vì chèn lặp lại ở từng `return`.

## Content message có cấu trúc — `MessageBlock` (từ `V2-01`, làn `V2`)

`V-06` nhận diện file kết quả AI tự sinh bằng cách chèn 1 chỉ báo text (`<!--sora-file:ten-file.md-->`) vào cuối `content`, rồi regex tách ra khi đọc — vẫn là "đoán" trên text thô, không mở rộng được cho nhiều phần/nhiều file trong 1 câu trả lời. `V2-01` định nghĩa cách lưu `content` thành danh sách phần (`MessageBlock`) rõ ràng thay vì 1 chuỗi; `V2-02` (chưa làm) sẽ đổi luồng `SendMessage` sang dùng cấu trúc này thay chỉ báo text, `V2-03` (chưa làm) đổi FE hiển thị theo từng block.

- `internal/history/content.go`: `MessageBlock{Type, Content, FileName}` (`Type` là `BlockTypeText`/`BlockTypeFile`); `ParseMessageContent(raw string) []MessageBlock` đọc được cả 3 dạng content đã/sẽ gặp trong DB, thử lần lượt: (1) JSON mảng block (định dạng mới, `V2-02` sẽ tạo ra) — khớp và không rỗng thì dùng; (2) chỉ báo `<!--sora-file:...-->` cũ (`V-06`) ở cuối chuỗi — khớp thì tách 2 block text+file; (3) không khớp gì (kể cả JSON hỏng) → 1 block `text` duy nhất, nội dung giữ nguyên — **không bao giờ lỗi/mất dữ liệu**, kể cả tin nhắn rất cũ từ trước `V-06`.
- `SerializeMessageContent(blocks) string`: `json.Marshal` thẳng, đã test roundtrip serialize→parse ra lại đúng y hệt.
- **Quy ước mới**: `internal/history` không import được `package main` (`app.go`) — nơi có `fileMarkerRe`/`extractGeneratedFile` gốc của `V-06` — nên `content.go` khai lại 1 regex y hệt (`legacyFileMarkerRe`), chấp nhận trùng lặp nhỏ để đọc đúng dữ liệu cũ, thay vì tái cấu trúc `app.go` ngoài phạm vi `V2-01`. Khi `V2-02` đổi luồng `SendMessage` sang dùng `MessageBlock` làm chính, cân nhắc xoá `extractGeneratedFile`/`fileMarkerRe` ở `app.go` và chỉ giữ bản trong `internal/history`.
### `V2-03` — FE render bong bóng chat theo `blocks`

- `useChat.ts`: `ChatMessage.blocks?: MessageBlock[]` (mirror `Message.blocks`/`ChatReply.blocks` từ BE); gán ở cả `doSend` (`reply.blocks ?? undefined`) và `loadConversation` (`m.blocks ?? undefined`) — cùng cách coi `null` → `undefined` đã dùng cho `generatedFile`/`crawledPage`.
- `HoiDapView.vue`: helper `messageBlocks(m)` — dùng `m.blocks` nếu có phần tử, không thì suy ra 1 block `text` từ `m.content` (tương thích message local-only chưa có `blocks`: bong bóng đang stream, user message, và hội thoại rất cũ không có `blocks`). Bong bóng assistant (không phải `markdownFile`/`crawledPage` — 2 tính năng khác, D-05/K-06, không đi qua `blocks`) lặp qua `messageBlocks(m)`: block `file` → chip + nút tải (mở đúng nội dung/tên của riêng block đó), block khác → render markdown như cũ. Một câu trả lời có thể có nhiều block `file` → nhiều chip, mỗi chip độc lập.
- `filePanelIndex` tách thành cặp `(filePanelIndex, filePanelBlockIndex)` — panel bên phải đọc đúng `messageBlocks(m)[filePanelBlockIndex]` thay vì `m.generatedFile`.
- **Đã xoá** `stripChatPreamble`/`HR_LINE_RE` (hack tách "câu dẫn chat" khỏi nội dung file bằng dòng `---`, từ `V-04`) — không còn cần thiết vì giờ đoạn dẫn và file kết quả đã là 2 block riêng biệt ngay từ BE, không phải tách thủ công ở FE nữa.
- Hội thoại cũ (trước `V2`, chỉ có `content`/không `blocks`) vẫn hiển thị đúng qua fallback của `messageBlocks()`; hội thoại rất cũ qua định dạng `V-06` (marker-in-text) BE đã tự tái tạo thành `blocks` ở `GetConversation` (`V2-02`), FE không cần biết gì về định dạng cũ.

### `V-07` — Resize width panel bên phải

- `HoiDapView.vue`: panel `sora-hoi-dap__insight` (`V-05`) có width cố định 300px, giờ đổi thành co giãn — `insightWidth` ref (mặc định 300, giới hạn `[240, 640]`), 1 `div.sora-hoi-dap__insight-resize-handle` phủ cạnh trái panel (`position: absolute; left: -3px`), `mousedown` trên handle gắn `mousemove`/`mouseup` lên `window` (không gắn trên chính handle, để vẫn bắt được khi chuột đã rời khỏi lúc kéo); `mouseup` gỡ 2 listener đó.
- Tính width mới: `startWidth - (clientX hiện tại - clientX lúc mousedown)` — panel nằm bên phải nên kéo *trái* (clientX giảm) mới làm panel *rộng ra*; `Math.min(Math.max(..., 240), 640)` chặn giới hạn.
- CSS: bỏ `width`/`flex: 0 0 300px` cố định, thay `min-width`/`max-width` (phòng hờ) + bind `:style="{ width: insightWidth + 'px' }"` trên `<aside>` làm nguồn thật.
- **Chỉ giữ trong phiên làm việc** — `insightWidth` là `ref` cấp component, không persist qua Cài đặt/DB (đúng phạm vi spec, giảm việc so với lưu lâu dài).

### `H-01` — Fix tiêu đề hội thoại vỡ ký tự UTF-8

- `SaveMessage` (`app.go`) sinh tiêu đề hội thoại mới bằng `title := content; if len(title) > 80 { title = title[:80] }` — cắt theo **byte** trong khi tiếng Việt có dấu là UTF-8 đa-byte, nên cắt rơi giữa ký tự có dấu → tiêu đề vỡ (`�`) ở cuối; cũng không trim khoảng trắng/xuống dòng đầu-cuối.
- Sửa thành `title := strings.TrimSpace(content); if runes := []rune(title); len(runes) > 80 { title = string(runes[:80]) }` — trim trước, cắt theo **rune** (không byte), giữ nguyên ngưỡng 80 ký tự.
- Chỉ sửa đúng đoạn sinh `title`, không đụng logic lưu message/luồng `SendMessage` khác; không hồi tố tiêu đề hội thoại cũ đã lưu trước đó.

### `H-02` — Tiêu đề khung chat theo đúng hội thoại đang mở

- `HoiDapView.vue` có `<div class="sora-hoi-dap__title">Tóm tắt báo cáo Q4</div>` hard-code sót từ prototype, không đổi theo hội thoại thật.
- Sửa: lấy thêm `historyItems` từ `useConversationHistory()` (đã có sẵn, `Conversation[]` kèm `title`); `conversationTitle` computed tìm phần tử có `id === conversationId.value`, không thấy (hội thoại mới chưa lưu) → `'Phiên hỏi đáp mới'`. Không thêm state/API mới.

### `V2-02` — `SendMessage`/`GetConversation` đổi sang dùng `MessageBlock`

- `MessageBlock`/`BlockTypeText`/`BlockTypeFile` **chuyển từ `internal/history` sang `pkg/types`** — giờ đi qua IPC (`ChatReply.Blocks`, `Message.Blocks`), nên phải định nghĩa ở `pkg/types` (mirror `types.ts`) theo quy ước dự án, không còn ở `internal/history` (tránh định nghĩa lặp). `internal/history/content.go` dùng `types.MessageBlock`.
- `fileMarkerInstruction` (`app.go`) đổi từ yêu cầu AI chèn chỉ báo `<!--sora-file:...-->` sang yêu cầu trả lời bằng **mảng JSON block** (`[{"type":"text"|"file","content":"...","filename":"..."}]`) khi cố ý tạo file — chỉ đổi nội dung hướng dẫn, vẫn 1 system message duy nhất như trước (xem mục V-06 phía trên).
- **Đã xoá** `fileMarkerRe`/`extractGeneratedFile` (regex riêng ở `app.go`) — thay bằng gọi thẳng `history.ParseMessageContent`/`SerializeMessageContent` (đã có từ `V2-01`, đọc được cả JSON mới lẫn marker cũ) ở cả `SendMessage` (lưu DB) lẫn `App.GetConversation` (đọc lại) — một nguồn đọc/ghi duy nhất, không còn 2 nơi tự đoán định dạng.
- `app.go` thêm 2 helper nhỏ dùng ở cả `SendMessage`/`GetConversation`: `joinTextBlocks(blocks) string` (nối các block `text` bằng `"\n\n"`, dùng làm `Content` hiển thị — tương thích ngược cho FE chưa đổi) và `firstFileBlock(blocks) *types.GeneratedFile` (lấy block `file` đầu tiên).
- Nội dung lưu trong cột `content` của DB giờ **luôn là JSON mảng block** (kể cả câu trả lời thường, 1 block `text` duy nhất) — không còn lưu raw text kèm marker như `V-06`. Dữ liệu cũ (plain string, marker cũ) vẫn đọc đúng qua `ParseMessageContent`, không cần di trú.

**Unwrap JSON lồng khi model tự bọc 2 lớp (từ `K3-04`)**: bug report thật (lane `K3`, xem mục "Lộ trình v3" phía dưới) cho thấy một số model yếu (vd `google/gemma-4-e2b` qua LM Studio) đôi khi trả đúng cấu trúc ngoài hợp lệ (1 block `text`) nhưng `Content` của block đó lại là **1 khối fenced JSON mảng block khác** (model nhầm lẫn giữa hướng dẫn format và nội dung cần trả lời, tự bọc output 2 lần). `ParseMessageContent` trước `K3-04` chỉ unwrap đúng 1 lớp nên hiện nguyên văn JSON/fence lồng ra UI. Fix: tách helper `tryParseBlocks(s) ([]MessageBlock, bool)` (logic parse 1 lớp cũ, tái dùng cho cả lớp ngoài lẫn vòng lặp unwrap) + `isRealBlock(inner)` (chặn trường hợp JSON hợp lệ nhưng không đúng cấu trúc `MessageBlock`, vd `[1,2,3]` hay thiếu field `type` — `json.Unmarshal` vẫn "thành công" với `Type`/`Content` rỗng do field không khớp bị bỏ qua, phải tự kiểm `Type != ""`). `ParseMessageContent` sau khi parse lớp ngoài, lặp tối đa `maxUnwrapDepth = 3` lần: chỉ tiếp tục unwrap khi kết quả hiện tại là **đúng 1 block `text`** (nhiều block → dừng ngay, tránh phá nội dung thật mà model tình cờ trả đúng nhiều block) và `Content` của nó parse tiếp được thành block hợp lệ.

### `PG-01` — `GetConversation` đổi hẳn sang phân trang (breaking IPC change)

- Hợp đồng IPC đổi: `GetConversation(id int64)` → `GetConversation(id int64, beforeMessageID int64, limit int)`; `types.ConversationDetail` thêm `HasMore bool` (mirror `types.ts`). Đây là thay đổi phá vỡ chữ ký cũ có chủ đích (lộ trình chấp nhận, ghi rõ trong `docs/lo-trinh-v2.md`: "giữ nguyên hành vi hiện có khi không truyền tham số phân trang là không khả thi").
- **`limit` có 2 tầng ý nghĩa khác nhau theo lớp gọi** — điểm dễ nhầm khi đọc code sau này:
  - Tầng `internal/history.Repository.GetConversation`: `limit <= 0` = **không giới hạn** (lấy toàn bộ, ASC, đúng hành vi trước `PG-01`).
  - Tầng `App.GetConversation` (IPC công khai FE gọi): `limit <= 0` bị **ép thành 20** trước khi gọi repository — đáp ứng tiêu chí "mặc định trả 20 message gần nhất".
  - Call site nội bộ trong `SendMessage` (build ngữ cảnh gửi model) gọi thẳng repository với `limit=0` → không giới hạn, mục đích giữ nguyên toàn bộ lịch sử cho model, tránh hồi quy chất lượng trả lời khi hội thoại dài (không đi qua lớp ép-20 của `App.GetConversation`).
- Phân trang dựa thẳng vào `id` tăng dần (không thêm cột/migration mới): trang đầu lấy `limit+1` dòng mới nhất (DESC) để biết `HasMore`, cắt về đúng `limit`, đảo lại ASC; trang sau truyền `beforeMessageID` = id message cũ nhất đã có.
- `useChat.ts` (`loadConversation`) gọi `GetConversation(id, 0, 0)` — chỉ để khớp chữ ký IPC mới, **chưa có** UX tải thêm khi cuộn lên đầu (đó là `PG-02`, làm sau).
