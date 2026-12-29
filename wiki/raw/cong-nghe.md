# Công nghệ sử dụng

## 0. Nền tảng chạy & môi trường thi công/test

- **Nền tảng người dùng cuối (mục tiêu sản phẩm):** Windows, macOS, Linux — Wails hỗ trợ build native cho cả ba, chạy hoàn toàn offline trên máy người dùng.
- **Môi trường thi công/test (các phiên Claude Code, container cloud):** chỉ có **Linux (Ubuntu)**, không có màn hình thật. Vì vậy mọi hạng mục trong `lo-trinh.md` phải **thi công và test được bằng công cụ dòng lệnh trên Linux**, cụ thể:
  - Biên dịch/chạy thử bằng `wails3 build`/`wails3 dev` mục tiêu Linux, dùng `Xvfb`/`xvfb-run` để có display ảo khi cần webview thật khởi động (không yêu cầu nhìn thấy cửa sổ bằng mắt).
  - Toàn bộ tiêu chí "xong" dựa trên: build không lỗi, `go test ./...`, `vitest run`, lint pass, và test tự động (unit/integration) — **không** dựa trên thao tác tay trên GUI thật.
  - So khớp UI với `prototype/*.dc.html` thực hiện bằng cách đọc code/snapshot (hoặc test snapshot/screenshot tự động nếu có công cụ), không phải mở app bằng mắt thường.
- **Lệnh Linux đã kiểm chứng (N-01, lịch sử — Wails v2, đã thay bằng `wails3` ở làn `W`):** Ubuntu 24.04 chỉ có `webkit2gtk-4.1`, nên `wails build` và `wails dev` phải thêm `-tags webkit2_41`. `wails dev` cần `WAILS_DEV_ALLOWED_HOSTS=wails.localhost`, nếu không webview bị từ chối host và log có lỗi. Build frontend xuất vào `app/core/frontend/dist` vì `go:embed` không đọc được thư mục cha.
- **Lệnh Linux hiện tại (Wails v3, từ `W-02`):** môi trường chỉ có GTK3/WebKit2GTK 4.1 (không có GTK4 mặc định của Wails v3), nên mọi lệnh Go/`wails3` đều cần `-tags gtk3`: `wails3 build -tags gtk3`, `xvfb-run -a wails3 dev` (đã cấu hình sẵn `EXTRA_TAGS=gtk3` trong `app/core/build/config.yml` cho dev mode). Chi tiết xem `wiki/pages/wails-v3-migration.md`.
- **Build/test riêng cho Windows và macOS không thực hiện được trong môi trường cloud này** (thiếu toolchain + máy thật). Các hạng mục liên quan (đóng gói đa nền tảng, kiểm thử UI trên từng OS) chỉ làm được khi có máy thật tương ứng — xem ghi chú ở `lo-trinh.md` mục "Làn X".
- Khi một hạng mục không thể verify đầy đủ trong môi trường cloud (ví dụ cần webview thật hiển thị, cần OS khác Linux), hạng mục đó phải ghi rõ giới hạn này trong tiêu chí xong và chỉ đánh `✅` phần verify được bằng công cụ dòng lệnh; phần còn lại để ở trạng thái cần người dùng tự kiểm tra trên máy thật.
- **Đóng gói/binary Linux đã kiểm chứng (X-03, lịch sử — Wails v2):** container cloud không có sẵn `wails` CLI (chỉ có Go module `wailsapp/wails/v2`) — cài bằng `go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.4` (khớp version `go.mod`), thêm `$(go env GOPATH)/bin` vào `PATH`. `wails doctor` báo thiếu `libwebkit` dù `libwebkit2gtk-4.1-dev` đã cài sẵn — false negative của doctor trên Ubuntu 24.04, không phải thiếu gói thật, bỏ qua cảnh báo và build thẳng. Lệnh build đã verify: `wails build -tags webkit2_41` (chạy trong `app/core`), ra binary tại `app/core/build/bin/sora-agent-studio`. Chạy thử bằng `xvfb-run -a ./build/bin/sora-agent-studio`, gửi `SIGTERM` sau vài giây: tiến trình thoát sạch (exit code 143 — đúng do nhận SIGTERM, không crash/panic/treo). DB SQLite + master key tạo đúng chỗ tại `~/.config/sora-agent-studio/app.db` và `~/.config/sora-agent-studio/master.key` (hàm `appDBPath`/`appMasterKeyPath` có sẵn ở `app/core/app.go`, không cần sửa code).
- **Đóng gói/binary Linux hiện tại (Wails v3, từ `W-02`):** CLI `wails3` cài qua `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0` (với `GOFLAGS=-tags=gtk3`), thêm `$(go env GOPATH)/bin` vào `PATH`. Lệnh build đã verify: `wails3 build -tags gtk3` (chạy trong `app/core`), ra binary tại `app/core/bin/sora-agent-studio`. Chạy thử bằng `xvfb-run -a ./bin/sora-agent-studio` ổn định, không crash. Build/test cho Windows/macOS **chưa** được verify trong môi trường cloud này — cần máy thật tương ứng (xem `lo-trinh.md` làn X).

## 1. Framework ứng dụng: Wails (Go + Vue)

- **Wails** làm nền tảng đóng gói app desktop: backend Go biên dịch thành binary native, frontend Vue chạy trong webview hệ điều hành (không bundle Chromium như Electron → nhẹ hơn nhiều).
- Go đảm nhiệm toàn bộ **core logic**: đọc/convert file, xử lý LLM, quản lý DB, business rule.
- Vue đảm nhiệm toàn bộ **UI**: hiển thị, tương tác người dùng, trình bày dữ liệu.

## 2. Kiến trúc: tách biệt Core (Go) và UI (Vue) qua cơ chế method binding của Wails

Nguyên tắc bắt buộc: **UI không chứa business logic**, Core không biết gì về cách dữ liệu được hiển thị.

> **Đính chính thuật ngữ (2026-12-28, lịch sử)**: trước đây tài liệu gọi cơ chế giao tiếp này là "IPC chuẩn"/"hợp đồng IPC" — dễ hiểu nhầm là một lớp IPC tự viết thêm (kiểu custom RPC/message bus). Thực tế project **không tự tạo lớp IPC nào** — toàn bộ giao tiếp Core↔UI dùng đúng cơ chế method binding gốc của Wails. "IPC" trong các mục còn lại của tài liệu/lộ trình chỉ là cách gọi tắt thông dụng cho "method bind qua Wails", không phải tên một cơ chế riêng.
>
> **Hiện trạng (sau `W-02`/`W-03` — Wails v3)**: project đã migrate từ Wails v2 sang v3 (làn `W`, chi tiết xem [[wails-v3-migration]] ở wiki). `App` (`app/core/app.go`) được đăng ký làm **service** qua `application.NewService(NewApp(app))` + `app.RegisterService(...)` trong `main.go` (API v3), thay vì `Bind: []interface{}{app}` của v2 — nhưng về bản chất vẫn là method bind trực tiếp trên struct `App`, không có lớp "service" trung gian tách rời trong `pkg/`; logic nghiệp vụ thật nằm ở các package con `internal/<domain>/` (vd `internal/connections/`, `internal/history/`, `internal/settings/`), `App` chỉ gọi xuống và expose ra UI. Binding TypeScript sinh tự động bằng CLI `wails3 generate bindings` vào `app/ui/bindings/sora-agent-studio/core/app.ts` (không còn sửa tay như thời `wailsjs` của v2).

- **Core (Go)** expose một tập hợp method cố định (bounded methods) trực tiếp trên struct `App`, đăng ký làm service qua cơ chế binding của Wails v3 — đây chính là **hợp đồng giao tiếp** giữa hai phía (không phải một lớp IPC tự viết).
- **UI (Vue)** gọi các method này như gọi hàm async bình thường (binding TS sinh bởi `wails3 generate bindings` tại `app/ui/bindings/sora-agent-studio/core/app.ts`), không gọi trực tiếp DB, filesystem hay LLM API.
- Mọi kiểu dữ liệu trao đổi qua method binding (request/response) phải được định nghĩa struct rõ ràng ở phía Go và có type tương ứng ở phía TypeScript (sinh tự động bằng `wails3 generate bindings`, vào `app/ui/bindings/sora-agent-studio/core/pkg/types/models.ts`).
- Core không phụ thuộc Vue; về lý thuyết có thể thay UI khác (CLI, web) mà không sửa Core.
- Sự kiện bất đồng bộ từ Core → UI (ví dụ: tiến trình convert file, streaming câu trả lời LLM) dùng cơ chế **event emit/listen** của Wails (`app.Event.Emit` ở Go, `Events.On` của gói `@wailsio/runtime` ở Vue), không polling.
- **Không hard-code tên event dạng chuỗi** (`"file:converted"`, `"chat:message"`...) rải rác trong code. Tên event phải được định nghĩa tập trung trong một file hằng số event riêng, cả hai phía Go và TypeScript cùng tham chiếu tới file này thay vì gõ tay chuỗi:
  - Go: `app/core/pkg/events/events.go` — khai báo hằng số, ví dụ `const EventFileConverted = "file:converted"`.
  - TypeScript: `app/ui/src/shared/events.ts` — khai báo đối tượng/enum tương ứng, giữ đúng giá trị chuỗi với phía Go.
  - Khi Core emit hoặc UI listen một event, luôn import hằng số từ file này, không viết literal string trực tiếp tại nơi gọi.

### Cấu trúc thư mục dự kiến (khung, sẽ chi tiết hoá khi code-map)

```
app/
├── core/         # Core: Go (Wails backend)
│   ├── internal/ # business logic, không export
│   └── pkg/      # types/events dùng chung cho method binding (hợp đồng Core↔UI); method bind trực tiếp trên App struct (app/core/app.go), không có lớp service riêng ở đây
└── ui/           # UI: Vue (Wails frontend)
    ├── src/
    │   ├── components/   # UI controls thuần, tự build
    │   ├── views/
    │   ├── styles/       # SCSS theo BEM
    │   └── shared/       # events.ts, types.ts — hợp đồng dùng chung với core
```

## 3. UI Components: build thuần từ đầu

- **Không dùng UI library/framework có sẵn** (không Element Plus, Vuetify, Ant Design Vue...).
- Mọi control (button, input, modal, dropdown, table...) tự thiết kế và code từ đầu, đảm bảo:
  - Kiểm soát hoàn toàn hành vi, style, accessibility.
  - Không phụ thuộc bundle size hay breaking change của thư viện ngoài.
- Mỗi component là một đơn vị độc lập: `.vue` (logic + template) + file `.scss` riêng.

## 4. Styling: SCSS + BEM, tiền tố `sora-*`

- Toàn bộ style viết bằng **SCSS**, không dùng CSS-in-JS hay utility-class framework (Tailwind...).
- Quy ước đặt tên theo **BEM** (Block\_\_Element--Modifier), mọi class bắt đầu bằng `sora-`:
  ```scss
  .sora-button { }
  .sora-button__icon { }
  .sora-button--primary { }
  .sora-button--disabled { }

  .sora-modal { }
  .sora-modal__header { }
  .sora-modal__body { }
  .sora-modal--fullscreen { }
  ```
- Biến dùng chung (màu, spacing, font, z-index...) định nghĩa tập trung trong SCSS variables/partials (ví dụ `_variables.scss`, `_mixins.scss`), import vào từng component.
- Không viết style trùng lặp giữa các component — phần dùng chung đưa vào partial import.

## 5. Dữ liệu: SQLite

- Toàn bộ dữ liệu local (lịch sử chat, metadata file đã nạp, cache nội dung `.md` đã convert, embedding cho RAG...) lưu trong **SQLite**, một file DB duy nhất trên máy người dùng.
- Go dùng driver/ORM SQLite (ví dụ `mattn/go-sqlite3` hoặc `modernc.org/sqlite` cho bản thuần Go không cần CGO) truy cập DB trực tiếp từ Core — UI không bao giờ chạm vào DB.
- Migration schema quản lý bằng file `.sql` versioned trong `app/core/database/migrations/` (tương tự pattern đã dùng ở dự án tham khảo sora-restaurant).

## 6. Định nghĩa dùng chung: const, enum, type, struct

- Mỗi phía (Core và UI) tập trung toàn bộ **const, enum, type/struct dùng chung nhiều nơi** vào một file định nghĩa duy nhất, không rải rác khai báo lặp lại ở từng file nghiệp vụ:
  - Go: `app/core/pkg/types/types.go` (hoặc tách theo domain nếu file quá lớn, nhưng vẫn trong cùng package `types`) — chứa struct request/response của các method bind qua Wails, enum trạng thái (ví dụ loại file, trạng thái convert, role chat...), const nghiệp vụ dùng chung.
  - TypeScript: `app/ui/src/shared/types.ts` — chứa type/interface tương ứng 1-1 với struct Go phía trên, enum/const dùng chung cho UI.
- Quy tắc: **không định nghĩa lại cùng một khái niệm ở nhiều nơi**. Nếu một struct/type được dùng ở từ 2 chỗ trở lên (kể cả chỉ trong nội bộ Core hoặc nội bộ UI), nó phải chuyển vào file định nghĩa chung này.
- File định nghĩa event (mục 2) và file định nghĩa type/const/enum/struct (mục này) là hai file tách biệt, không gộp chung, để dễ tra cứu và tránh xung đột khi nhiều người cùng sửa.

## 7. Chất lượng code: type safety, lint, unit test đầy đủ

### Go (Core)

- **Type safety:** tận dụng type hệ thống tĩnh của Go, không dùng `interface{}`/`any` tràn lan; struct rõ ràng cho mọi dữ liệu qua method binding.
- **Lint:** `golangci-lint` (gộp `govet`, `staticcheck`, `errcheck`, `gosimple`...) chạy trong CI và trước khi commit.
- **Unit test:** package chuẩn `testing` của Go, coverage cho business logic ở `internal/` (parser, converter, LLM client, DB repository).

### Vue/TypeScript (UI)

- **Type safety:** toàn bộ code viết bằng **TypeScript** (không `.js` thuần), bật `strict: true` trong `tsconfig.json`.
- **Lint:** ESLint (với plugin Vue + TypeScript) + Prettier để format thống nhất.
- **Unit test:** Vitest (đi kèm hệ sinh thái Vite mà Wails dùng) cho component logic và composables; Vue Test Utils cho test render component.

### Kiểm tra bắt buộc trước khi merge

- `golangci-lint run` (Go) — pass không lỗi.
- `go test ./...` (Go) — pass.
- `eslint .` + `vue-tsc --noEmit` (type check) (Vue/TS) — pass không lỗi.
- `vitest run` (Vue/TS) — pass.

## 8. Tóm tắt quyết định

| Hạng mục | Lựa chọn |
|---|---|
| App framework | Wails (Go + Vue) |
| UI components | Tự build thuần, không dùng UI library |
| Styling | SCSS, BEM, tiền tố `sora-*` |
| Database | SQLite (file local) |
| Giao tiếp Core ↔ UI | Method binding gốc của Wails v3 (service `App` đăng ký qua `RegisterService`, bind trực tiếp method trên struct `App`, không có lớp IPC tự viết) + event emit/listen của Wails (`@wailsio/runtime`) |
| Tên event | Không hard-code string, định nghĩa tập trung ở file events (Go + TS) |
| Const/enum/type/struct dùng chung | Định nghĩa tập trung ở một file types riêng mỗi phía (Go + TS) |
| Type safety | Go struct tĩnh + TypeScript strict mode |
| Lint | golangci-lint (Go), ESLint + Prettier (Vue/TS) |
| Unit test | `go test` (Go), Vitest + Vue Test Utils (Vue/TS) |

## 9. Bảo mật dữ liệu tại rest

> Mục này được bổ sung (2026-12-28) sau khi rà soát `lo-trinh.md` chưa có tiêu chí mã hoá cho dữ liệu nhạy cảm. Hai hạng mục liên quan: `S-08` (mã hoá `api_key`) và `X-04` (spike mã hoá toàn bộ DB SQLite) — xem `lo-trinh.md` mục 6 và 10.

- **Hiện trạng (từ S-02)**: `api_key` trong bảng `model_connections` đang lưu **plaintext** trong file SQLite cục bộ. Đây là lựa chọn tạm thời ở giai đoạn khung CRUD, có ghi TODO ngay tại migration/struct liên quan — `S-08` xử lý TODO này bằng mã hoá đối xứng (AES-256-GCM) trước khi ghi DB, khoá mã hoá (master key) sinh ngẫu nhiên và lưu file riêng (không phải trong chính file DB) ở thư mục user data, quyền file hạn chế.
- **Driver SQLite đang dùng**: `modernc.org/sqlite` (pure Go, không CGO) — chọn vì tránh phụ thuộc toolchain C khi build Linux cloud và cross-build Windows/macOS sau này (xem mục 5). Driver này **không hỗ trợ sẵn** mã hoá file DB kiểu SQLCipher (SQLCipher là bản fork SQLite3 cần CGO + thư viện OpenSSL/libcrypto). Đổi sang SQLCipher sẽ đánh đổi lại toolchain CGO đã tránh — cần cân nhắc kỹ ở `X-04` trước khi quyết định.
- **Kết luận spike `X-04`** (2026-12-28, giới hạn 3 giờ): đánh giá 3 phương án mã hoá toàn bộ file DB (lịch sử chat, nội dung file đã nạp/convert).
  - **SQLCipher — không khả thi trong giai đoạn này.** Cần CGO + OpenSSL/libcrypto, xung đột trực tiếp với `modernc.org/sqlite` (pure Go) đang dùng — phải đổi driver, viết lại toàn bộ lớp data access, và kéo CGO cross-compile toolchain (mingw cho Windows, osxcross cho macOS) trở lại vào pipeline build mà `X-03` đã né để giữ build đơn giản trên môi trường cloud Linux. Chi phí/rủi ro cao hơn hẳn lợi ích so với 2 phương án còn lại.
  - **Mã hoá tầng file hệ điều hành (mã hoá/giải mã nguyên file DB khi app mở/đóng) — không khuyến nghị tự xây.** App cần DB mở liên tục trong suốt phiên chạy (Wails long-running), nên "mã hoá khi đóng" không bảo vệ được lúc crash/mất điện — dễ để lại bản DB plaintext (hoặc file tạm giải mã) không được mã hoá lại, và xoá an toàn (secure delete) không đảm bảo được trên SSD. Lợi ích thực tế trùng lặp với mã hoá ổ đĩa cấp hệ điều hành (BitLocker/FileVault/LUKS) mà người dùng desktop nên đã bật — tự làm thêm một lớp kém tin cậy hơn là không đáng.
  - **Mã hoá riêng từng cột nhạy cảm theo pattern `S-08` (khuyến nghị, khả thi).** Tái dùng nguyên `internal/crypto` (AES-256-GCM, master key đã có tại `S-08`) để mã hoá các cột nội dung nhạy cảm khác (nội dung tin nhắn chat, nội dung file đã nạp/convert) trước khi ghi DB — không đổi driver, không đổi toolchain build, dùng lại đúng cơ chế migration + master key đang có. Đánh đổi: mất khả năng `LIKE`/full-text search trực tiếp trên cột đã mã hoá (ciphertext không search được) — cần lọc/giải mã ở tầng ứng dụng hoặc search theo cột phụ không nhạy cảm (ví dụ tiêu đề); với quy mô dữ liệu một người dùng desktop (không phải multi-tenant server), chi phí giải mã khi đọc là chấp nhận được.
  - **Đề xuất kế tiếp**: tách hạng mục thi công thật theo từng bảng — `X-04a` (mã hoá nội dung tin nhắn chat) và `X-04b` (mã hoá nội dung file đã nạp/convert) — cả hai nối tiếp pattern `S-08`, không cần spike thêm.
