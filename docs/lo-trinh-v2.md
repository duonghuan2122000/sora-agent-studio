# Lộ trình triển khai v2 — Plugin & Update App

Đi kèm [lộ trình v1](lo-trinh.md) (không sửa file đó — các hạng mục dưới đây là lộ trình bổ sung cho tính năng Plugin). Prototype UI tham khảo ở [`prototype/Plugins.dc.html`](../prototype/README.md) (artifact: https://claude.ai/artifact/PG89A5EsTbRb3mcDKjLdyK).

Theo đúng nguyên tắc chia việc ở `lo-trinh.md` mục 1: mỗi hạng mục dưới 4 giờ, một PR nhỏ hoàn thiện cả thi công lẫn test, hợp đồng kiểu dữ liệu/IPC đi trước, UI dựng theo prototype với mock trước rồi mới nối dữ liệu thật.

## 1. Làn mới: `P` — Plugin (Connectors & Skills)

| Làn | Phạm vi | Dựa theo |
| --- | --- | --- |
| `P` — Plugin | Tool-calling core cho LLM, CRUD + thực thi Connector (gọi API ngoài thay vì model tự đoán), lưu trữ + nạp Skill (hướng dẫn agent theo progressive disclosure), màn hình Plugin (tab Connectors/Skills) | `prototype/Plugins.dc.html`, nghiên cứu "tính năng plugin cho app" |

**Phụ thuộc vào lộ trình v1**: `M-08` (gọi LLM cơ bản), `M-09` (system prompt), `S-01` (khung Cài đặt) phải `✅` trước khi bắt đầu làn `P`; `M-10`/`A-07` không bắt buộc nhưng nên xong trước `P-05` để tránh sửa lại cách ghép prompt nhiều lần.

**Quy ước file riêng cho làn `P`** (tránh xung đột với làn `M`/`S` đã có):

| Chỗ | Cách tránh |
| --- | --- |
| `app/core/internal/connectors/` | Package riêng cho CRUD + thực thi connector, không sửa `internal/llm` ngoài phần thêm `tools`/`tool_calls` |
| `app/core/internal/skills/` | Package riêng cho lưu trữ + nạp skill (tier 2/3) |
| `app/core/database/migrations/` | Chỉ thêm file migration mới (`connectors`, `skills`), không sửa migration làn khác |
| `app/ui/src/views/Plugins.vue` (mới) | View riêng cho màn Plugin, không sửa view Hỏi đáp/Cài đặt |
| `app/ui/src/components/sora-connector-*`, `sora-skill-*` | Component riêng cho 2 tab Connectors/Skills |

## 2. Các hạng mục

| Mã | Hạng mục | Phạm vi | Giờ | Phụ thuộc | Tiêu chí xong |
| --- | --- | --- | --- | --- | --- |
| P-01 | Hợp đồng kiểu dữ liệu `Connector`, `Skill`, `ToolCall` trong `app/core/pkg/types/types.go` + `app/ui/src/shared/types.ts`; event `TOOL_CALL_STARTED`/`TOOL_CALL_DONE` trong `events.go`/`events.ts` | N (hợp đồng) | 2 | M-08 (hđ) | Build Go + `vue-tsc --noEmit` qua; review hợp đồng khớp field dùng ở P-02..P-07 |
| P-02 | Tool-calling core: mở rộng `internal/llm.Chat` nhận danh sách `tools` (OpenAI-compatible) và trả về `tool_calls` thay vì chỉ `content`; vòng lặp model → tool_call → (app thực thi) → `role:"tool"` → gọi lại model, có giới hạn số vòng lặp | BE | 3 | P-01 | Unit test: mock response có `tool_calls` → `Chat` trả đúng struct; vòng lặp dừng đúng khi vượt giới hạn cấu hình |
| P-03 | Bảng `connectors` (migration `.sql`) + CRUD trong `internal/connectors`: tạo/sửa/xoá/bật-tắt, lưu `name, description, method, url_template, headers_json, params_schema_json, response_mapping, auth_type, enabled`; API key mã hoá tại rest dùng `internal/crypto` (như `model_connections`) | BE | 3 | N-02 (hđ), P-01 | Unit test CRUD qua SQLite in-memory/tmp file; API key lưu DB không ở dạng plaintext |
| P-04 | Executor connector: từ 1 bản ghi `connectors` + tham số do model cung cấp → dựng HTTP request (URL template, headers, auth), gọi, validate response theo `params_schema_json`, map lỗi (timeout, 4xx/5xx) thành thông báo rõ ràng cho model; allowlist domain nếu cấu hình; audit log mỗi lần gọi | BE | 3 | P-03 | Unit test: given connector mẫu (mock HTTP server) → gọi đúng request, parse đúng response; request tới domain ngoài allowlist (khi bật) bị chặn |
| P-05 | Ghép tool-calling vào luồng `SendMessage` (M-08): danh sách connector đang bật (P-03) được build thành `tools` gửi kèm `internal/llm.Chat` (P-02); khi model trả `tool_calls` → gọi executor (P-04) → ghép kết quả vào `chatHistory` → gọi lại model; nối `ProcessingSteps` hiển thị bước "Gọi connector X" | BE | 3 | P-02, P-04, M-08, M-09 (hđ) | Hỏi một câu khớp mô tả connector mẫu (vd "thời tiết hôm nay ở Hà Nội") → model gọi đúng connector thay vì tự bịa; `ProcessingSteps` hiện bước gọi connector |
| P-06 | Bảng `skills` (migration `.sql`) + lưu trữ skill theo progressive disclosure: metadata (`id, name, description, enabled`) trong DB, nội dung `SKILL.md` + file đính kèm trong `<user-data>/skills/<id>/` (`internal/skills`) | BE | 2 | N-02 (hđ) | Unit test: tạo skill → đọc lại đúng metadata từ DB và đúng nội dung từ file; xoá skill xoá cả thư mục |
| P-07 | Nạp skill vào prompt: khi `SendMessage` build system layer (M-09), luôn kèm metadata (name + description) của mọi skill đang bật (tier 1); khi model/luồng xác định skill khớp (theo mô tả hoặc model tự chọn qua tool `load_skill`), nạp toàn bộ nội dung `SKILL.md` (tier 2) vào context cho lượt đó | BE | 3 | P-06, P-05, M-09 | Unit test: có 2 skill bật, câu hỏi khớp mô tả skill A → context gửi lên model chứa nội dung `SKILL.md` của A, không chứa của skill B (chỉ metadata) |
| P-08 | FE: dựng `app/ui/src/views/Plugins.vue` + route `/plugins` đúng `prototype/Plugins.dc.html` (tab Connectors/Skills, sidebar có mục "Plugin" đứng trước "Cài đặt"), dữ liệu mock trước | FE | 3 | C-01..C-08 (hđ) | So khớp bằng mắt với `prototype/Plugins.dc.html`; chuyển tab Connectors/Skills hoạt động; `vitest run` qua |
| P-09 | FE: nối tab Connectors trong `Plugins.vue` với IPC thật (P-03/P-04) — danh sách, thêm/sửa/xoá, bật/tắt, "Thử gọi connector" gọi executor và hiện kết quả | FE | 3 | P-03, P-04, P-08 | Thêm 1 connector mới qua form → lưu DB thật, hiện trong danh sách; bấm "Thử gọi" trả về kết quả thật (hoặc lỗi rõ ràng) |
| P-10 | FE: nối tab Skills trong `Plugins.vue` với IPC thật (P-06) — danh sách, thêm/sửa/xoá, bật/tắt, upload file `.md` hoặc nhập trực tiếp nội dung `SKILL.md` | FE | 2 | P-06, P-08 | Thêm 1 skill mới (nhập trực tiếp hoặc upload `.md`) → lưu thật, hiện trong danh sách; bật/tắt skill cập nhật đúng trạng thái |

## 3. Làn mới: `W` — Nâng cấp Wails v2 → v3 (tiền đề cho Update App)

| Làn | Phạm vi | Dựa theo |
| --- | --- | --- |
| `W` — Nâng cấp Wails v3 | Migrate khung ứng dụng từ Wails v2 sang v3 (API `application.New`, CLI `wails3`, binding FE mới) để dùng được package updater chính thức ở làn `U` | https://v3.wails.io/migration/v2-to-v3/ |

**Vì sao cần làn này**: guide `wails.io/guides/updater/` (dùng ở làn `U`) thuộc **Wails v3** (`github.com/wailsapp/wails/v3/pkg/updater`), phụ thuộc API `application.New`/`app.Updater` chỉ có ở v3 — không gắn được vào Wails v2 hiện tại của dự án (xem ghi chú đổi quyết định ở `lo-trinh.md` mục 1, "Ghi chú cơ chế Wails"). Làn `W` migrate khung sang v3 **trước**, để làn `U` dùng thẳng package updater chính thức thay vì tự xây cơ chế tương đương.

**Phụ thuộc vào lộ trình v1**: `N-01` (scaffold Wails) phải `✅` trước khi bắt đầu `W`. Làn `W` phải `✅` trước khi bắt đầu `U-04`/`U-05` (các hạng mục còn lại của `U` không cần v3, xem cột Phụ thuộc).

**Quy ước khi thi công làn `W`**: vì đây là đổi khung nền tảng (ảnh hưởng mọi làn), chỉ thi công khi đã gom đủ các làn khác đang dang dở về trạng thái ổn định (không có PR đang mở sửa `app/core/app.go`/`app/ui/wailsjs/`), tránh conflict lớn khi rebase. Nên làm trong 1 nhánh riêng, review kỹ trước khi merge.

| Mã | Hạng mục | Phạm vi | Giờ | Phụ thuộc | Tiêu chí xong |
| --- | --- | --- | --- | --- | --- |
| ✅ W-01 | Cài CLI `wails3` (song song `wails` v2 trong lúc migrate), tạo nhánh thử nghiệm, đối chiếu migration guide v3 để liệt kê checklist thay đổi cần thiết cho `app/core` (chuyển `wails.Run(&options.App{...})` sang `application.New(application.Options{...})` + `app.Run()`, cách bind method/event mới) — chỉ lập checklist, chưa sửa code | N (chuẩn bị) | 2 | N-01 | Checklist migration viết ra đầy đủ, liệt kê từng điểm khác biệt API v2→v3 ảnh hưởng tới `app/core/app.go` và các file bind method hiện có |
| ✅ W-02 | Migrate `app/core/app.go` + entrypoint sang API Wails v3 (`application.New`, đăng ký service/method binding kiểu mới) theo checklist `W-01`; giữ nguyên toàn bộ method/event hiện có (không đổi hợp đồng IPC) | BE | 4 | W-01 | `go build ./...` qua; toàn bộ `go test ./...` hiện có vẫn pass không sửa test; app chạy được qua `wails3 dev` (dùng `xvfb-run` như hướng dẫn môi trường Linux) |
| ✅ W-03 | Cập nhật sinh binding FE: chạy `wails3 generate bindings`, thay thế `app/ui/wailsjs/` cũ bằng binding v3 mới; sửa các import ở `app/ui/src/composables`/`views` nếu đường dẫn/API gọi đổi tên, không đổi logic nghiệp vụ | FE | 3 | W-02 | `vue-tsc --noEmit` + `vitest run` qua; toàn bộ composable gọi IPC (vd `useChat`, `useConnections`) hoạt động đúng như trước (test cũ không cần sửa logic, chỉ sửa import nếu cần) |
| ✅ W-04 | Cập nhật tài liệu: sửa `CLAUDE.md`/`wiki/pages/kien-truc-ky-thuat.md`/`cong-nghe.md` — bỏ ghi chú "giữ nguyên Wails v2", thay bằng hướng dẫn build/dev theo CLI `wails3`; cập nhật script `scripts/` nếu có script gọi `wails` v2 trực tiếp | N (tài liệu) | 1 | W-03 | Review tài liệu không còn chỗ nào nhắc "Wails v2" là quyết định hiện tại; lệnh build/dev ghi trong tài liệu chạy đúng với `wails3` |

## 4. Làn mới: `U` — Update App (CD build + thông báo phiên bản mới)

| Làn | Phạm vi | Dựa theo |
| --- | --- | --- |
| `U` — Update App | Luồng CD build/publish app trên GitHub Actions (trigger thủ công), kiểm tra phiên bản mới + thông báo trong app | GitHub Actions, https://wails.io/guides/updater/ |

**Phụ thuộc vào lộ trình v1**: `N-01` (scaffold Wails) phải `✅` trước khi bắt đầu `U-01`..`U-03`/`U-06`/`U-07`; **`U-04`/`U-05` phụ thuộc làn `W` đã `✅`** (dùng package updater chính thức của Wails v3 thay vì tự xây). Làn `U` không phụ thuộc làn `P`.

**Quy ước file riêng cho làn `U`**:

| Chỗ | Cách tránh |
| --- | --- |
| `.github/workflows/release.yml` (mới) | Workflow riêng cho build/publish, không sửa workflow CI test đã có |
| `app/core/internal/updater/` | Package riêng cho logic kiểm tra/so sánh phiên bản, không sửa `internal/llm`/`internal/settings` |
| `app/ui/src/composables/useAppUpdate.ts` (mới) | Composable riêng cho state "có bản cập nhật mới", không sửa composable khác |
| `VERSION` (file mới ở root) | Nguồn phiên bản duy nhất — CI và app đều đọc từ đây, không hard-code version rải rác |

| Mã | Hạng mục | Phạm vi | Giờ | Phụ thuộc | Tiêu chí xong |
| --- | --- | --- | --- | --- | --- |
| ✅ U-01 | Thêm file `VERSION` ở root (semver, vd `0.1.0`) làm nguồn phiên bản duy nhất; script `scripts/version.sh` đọc file này, dùng trong cả CI lẫn build local (`wails build -ldflags "-X main.version=$(cat VERSION)"`) | N (hạ tầng) | 1 | N-01 | Chạy `wails build` local → binary in ra đúng version từ `VERSION` (qua lệnh `--version` hoặc log khởi động) |
| ✅ U-02 | Workflow GitHub Actions `.github/workflows/release.yml`, trigger `workflow_dispatch` (thủ công — khớp yêu cầu "khi tôi yêu cầu publish app"), input `version` (hoặc đọc từ `VERSION`); job matrix build Wails cho `windows-latest`, `macos-latest`, `ubuntu-latest` | N (CI) | 3 | U-01 | Chạy `workflow_dispatch` trên GitHub (hoặc `act`/dry-run cấu hình YAML hợp lệ qua `actionlint`) → 3 job build chạy, mỗi job tạo ra artifact binary tương ứng OS |
| ✅ U-03 | Job release: sau khi build xong cả 3 OS, tạo GitHub Release với tag `vX.Y.Z` (từ `VERSION`), đính kèm 3 artifact; publish release notes tự động từ commit log (hoặc file `CHANGELOG.md` nếu có) | N (CI) | 2 | U-02 | Chạy workflow → có 1 GitHub Release mới đúng tag, đủ 3 file đính kèm, ở trạng thái "Latest release" |
| ✅ U-04 | Tích hợp package updater chính thức `github.com/wailsapp/wails/v3/pkg/updater` + provider GitHub Releases (theo `W` đã migrate xong v3): cấu hình `app.Updater` trỏ repo GitHub, kiểm tra bản mới dựa trên tag release (từ `U-03`) so với version hiện tại (`U-01`) | BE | 2 | W (✅), U-03 (hđ) | Unit test/tích hợp: mock provider trả về release mới hơn/cũ hơn/bằng version hiện tại → updater báo đúng 3 trường hợp; lỗi mạng không làm app crash |
| ✅ U-05 | Ký bản phát hành: tạo cặp khoá Ed25519 theo đúng hướng dẫn `v3.wails.io/guides/updater` (`ssh-keygen`), lưu private key trong GitHub Secrets để CI ký asset khi publish release (U-03), public key nhúng vào binary lúc build (qua `W-02`); updater (U-04) xác thực chữ ký trước khi coi bản tải về là hợp lệ | BE+N (CI) | 3 | U-04, W (✅) | Unit test/tích hợp: asset có chữ ký hợp lệ → verify pass; asset bị sửa (giả lập tấn công) → verify fail, app không coi là bản phát hành hợp lệ |
| ✅ U-06 | IPC + event: method `CheckForUpdate()` bind cho FE gọi `internal/updater` (U-04), event `UPDATE_AVAILABLE` kèm version mới + link tải khi có bản mới; hợp đồng trong `types.go`/`types.ts`, `events.go`/`events.ts` | N (hợp đồng) + BE | 1 | U-04 | Build Go + `vue-tsc --noEmit` qua; unit test method trả đúng event khi checker báo có bản mới |
| ✅ U-07 | FE: composable `useAppUpdate.ts` gọi `CheckForUpdate` khi mở app (hoặc định kỳ), lắng nghe `UPDATE_AVAILABLE`; banner/toast thông báo "Có bản cập nhật mới vX.Y.Z" kèm nút mở link tải, dùng lại component `sora-*` sẵn có (không tạo component mới nếu đã có mẫu phù hợp trong `Components.dc.html`) | FE | 2 | U-06, C-01..C-08 (hđ) | Mở app với bản mock "có update" → banner hiện đúng version + link; đóng banner không hiện lại trong cùng phiên; `vitest run` qua |

## 5. Làn mới: `V` — Preview Markdown trong khung chat

| Làn | Phạm vi | Dựa theo |
| --- | --- | --- |
| `V` — Preview Markdown | Render nội dung `.md` (đã convert ở làn `D`) thành HTML có định dạng thật (heading, bảng, bold, list...) ngay trong khung chat Hỏi đáp, thay vì chỉ hiện text thô | `prototype/Main.dc.html` (lượt 2), `D-05` |

**Vì sao cần làn này**: `D-05` (đã `✅`) mới hiện nội dung `.md` dạng text thô trong khối `<pre>` (đúng như prototype gốc lúc đó). Làn `V` nâng cấp khối đó thành preview render thật, giữ nguyên nút "Tải file .md" đã có.

**Phụ thuộc vào lộ trình v1**: `D-05` (✅) phải xong trước khi bắt đầu `V`.

**Quy ước file riêng cho làn `V`**:

| Chỗ | Cách tránh |
| --- | --- |
| `app/ui/src/components/sora-markdown-preview/` (mới) | Component riêng, không sửa các component `sora-*` khác |
| `app/ui/src/views/HoiDapView.vue`, `useChat.ts` | Chỉ thay phần render khối markdown đã có (D-05), không sửa logic chat/IPC khác |

| Mã | Hạng mục | Phạm vi | Giờ | Phụ thuộc | Tiêu chí xong |
| --- | --- | --- | --- | --- | --- |
| ✅ V-01 | Thêm dependency `marked` (hỗ trợ GFM, kể cả bảng — khớp mẫu bảng trong `Main.dc.html`) + `dompurify` (sanitize HTML chống XSS vì nội dung `.md` có thể bắt nguồn từ file người dùng tải lên); dựng component `sora-markdown-preview` (Vue, SCSS BEM `sora-markdown-preview__*`, tái dùng biến màu/typography đã có) nhận prop `source: string` → render HTML đã sanitize | FE | 3 | — | Unit test (`vitest`): heading/bold/list/bảng render đúng thẻ HTML tương ứng; nội dung chứa `<script>`/`onerror=` bị loại bỏ sau sanitize, không còn thực thi được |
| ✅ V-02 | Thay khối `<pre>` hiển thị "Nội dung đã chuyển đổi sang Markdown" trong `HoiDapView.vue` (nối từ `D-05`) bằng `sora-markdown-preview` (V-01); giữ nguyên nút "Tải file .md" đã có | FE | 2 | V-01, D-05 | Hỏi "xem nội dung file dạng markdown" → khối trả lời hiện bảng/heading/bold được render thật (không còn text thô có ký tự `#`/`|`/`**`); nút "Tải file .md" vẫn hoạt động đúng |
| ✅ V-03 | Thêm toggle "Xem preview / Xem mã nguồn" trên khối markdown (V-02) — mặc định hiện preview đã render, bấm chuyển sang xem `.md` thô (dùng lại pattern tabs `sora-tabs` đã có ở Component Library) | FE | 2 | V-02, C-06 (hđ) | So khớp bằng mắt với pattern tabs trong `Components.dc.html`; bấm toggle chuyển qua lại đúng giữa preview và mã nguồn thô; `vitest run` qua |
| ✅ V-04 | Bug: nút "Tải file .md" (V-02) chỉ gắn theo khối markdown có nguồn từ file đã convert (`D-05`); câu trả lời do LLM tự sinh nội dung markdown theo yêu cầu chat (vd "tạo file .md tổng hợp...") không đi qua `D-05` nên không có nút tải. Sửa `sora-markdown-preview`/`HoiDapView.vue`: mọi khối nội dung được render bởi `sora-markdown-preview` (bất kể nguồn gốc D-05 hay message text thường được nhận diện là markdown) đều hiện nút "Tải file .md", sinh file từ đúng nội dung markdown đang hiển thị | FE | 2 | V-01, V-02 | Hỏi LLM tạo nội dung markdown bất kỳ (không upload file) → khối trả lời hiện nút "Tải file .md"; bấm tải ra đúng nội dung markdown đó; khối từ `D-05` vẫn tải đúng như cũ; `vitest run` qua |
| ✅ V-05 | Khối markdown trong chat (file `.md` kết quả, dù từ `D-05` hay AI tự sinh — V-04) đang hiện toàn bộ nội dung ngay trong bong bóng chat, dài thì chiếm hết khung chat. Đổi thành: trong bong bóng chat chỉ hiện 1 "file chip" gọn (tên file/nhãn + icon, giống `sora-file-chip` đã có ở Component Library) kèm nút "Tải file .md" như cũ; bấm vào chip → mở nội dung đầy đủ (preview đã render + toggle mã nguồn, tái dùng `sora-markdown-preview`/`sora-tabs` của V-01/V-03) ở panel bên phải, tái dùng cấu trúc `<aside class="sora-hoi-dap__insight">` đã có (Chỉ số nổi bật) — đổi tên thành panel dùng chung nhiều loại nội dung (chỉ số nổi bật hoặc nội dung file), đóng panel này thì đóng panel kia nếu cả hai cùng mở cùng lúc | FE | 3 | V-02, V-03, V-04, C-06 (hđ) | Hỏi LLM tạo nội dung markdown dài → bong bóng chat chỉ hiện file chip gọn, không hiện toàn bộ nội dung; bấm chip → panel bên phải mở, hiện đúng nội dung (preview + toggle mã nguồn) của đúng file đó; nút "Tải file .md" trên chip vẫn tải đúng nội dung; `vitest run` qua |
| ✅ V-06 | `V-05` hiện đang quyết định hiện file chip bằng heuristic đoán ý định từ **câu hỏi** người dùng (`wantsMarkdownFile`, regex `.md`/`markdown`) — dễ sai (từ khoá trùng ngẫu nhiên, hoặc câu hỏi diễn đạt khác không chứa đúng từ khoá). Đổi sang nguồn đáng tin hơn: ép prompt hệ thống yêu cầu LLM khi cố ý tạo nội dung dạng file `.md` phải trả về kèm chỉ báo kiểu file tường minh (ví dụ 1 dòng JSON nhỏ ở cuối: `{"fileType":"md","fileName":"..."}`, hoặc field tương tự theo định dạng response hiện có) — BE (`app/core`) phát hiện chỉ báo này khi nhận response từ LLM, tách khỏi nội dung hiển thị, gắn vào `ChatReply` (hợp đồng `pkg/types/types.go` ↔ FE `shared/types.ts`) như trường mới (ví dụ `GeneratedFile{Name, Content}` hoặc mở rộng `markdownFile`); FE bỏ hẳn `wantsMarkdownFile`/`precedingUserWantsMarkdownFile`, chỉ dựa vào trường BE trả về để quyết định hiện file chip | BE+FE | 3 | V-05 | Hỏi LLM tạo nội dung markdown theo nhiều cách diễn đạt khác nhau (không nhất thiết chứa từ "markdown"/".md") → BE nhận diện đúng chỉ báo LLM trả về, FE hiện file chip đúng các trường hợp đó; câu hỏi không có chủ ý tạo file (kể cả khi trả lời có cú pháp markdown) → không hiện chip; `go test`/`vitest run` qua |
| ✅ V-07 | Panel bên phải xem nội dung file (`<aside class="sora-hoi-dap__insight">`, V-05) đang có width cố định — cho phép người dùng kéo cạnh trái panel để co giãn width (kéo chuột, có min/max width hợp lý), width chọn giữ nguyên trong phiên làm việc (không cần lưu lại qua lần mở app sau) | FE | 2 | V-05 | Kéo cạnh trái panel → width panel đổi theo đúng vị trí chuột, trong khoảng min/max hợp lý; thả chuột giữ nguyên width đã kéo cho các lần mở panel tiếp theo trong cùng phiên; `vitest run` qua |

## 6. Làn mới: `T` — Thu gọn System Tray & Thông báo khi có trả lời

| Làn | Phạm vi | Dựa theo |
| --- | --- | --- |
| `T` — Tray & Notification | Bấm nút X thu nhỏ app xuống system tray thay vì thoát; khi đang ở tray và một phiên hỏi đáp nhận đủ câu trả lời → gửi OS notification; click notification → khôi phục cửa sổ và mở đúng phiên đó | Yêu cầu nghiệp vụ mới |

**Phụ thuộc vào lộ trình v1**: `N-01` (scaffold Wails), `M-08` (gọi LLM, có `conversationID`) phải `✅` trước khi bắt đầu.

**Lưu ý môi trường**: icon tray thật và popup OS notification thật **không kiểm chứng được bằng mắt** trong môi trường cloud Linux không GUI (xem `cong-nghe.md` mục 0, giống ghi chú ở `X-03`) — mỗi hạng mục dưới đây vẫn yêu cầu build/test tự động qua được; phần hiển thị thật trên Windows/macOS/Linux desktop cần verify thủ công trên máy thật trước khi đánh dấu `✅` cuối cùng của cả làn.

**Quy ước file riêng cho làn `T`**:

| Chỗ | Cách tránh |
| --- | --- |
| `app/core/internal/tray/` (mới) | Package riêng cho systray + override đóng cửa sổ, không sửa `internal/llm`/`internal/history` ngoài điểm móc sự kiện ở `SendMessage` |
| `app/core/internal/notify/` (mới) | Package riêng cho gửi OS notification + xử lý click |
| `app/ui/src/composables/useFocusConversation.ts` (mới) | Composable riêng lắng nghe event focus phiên, không sửa `useChat.ts` ngoài 1 điểm gọi |

| Mã | Hạng mục | Phạm vi | Giờ | Phụ thuộc | Tiêu chí xong |
| --- | --- | --- | --- | --- | --- |
| ✅ T-01 | Thêm thư viện systray cross-platform (vd `github.com/energye/systray`, hỗ trợ Windows/macOS/Linux, phổ biến với Wails v2) vào `internal/tray`; khởi tạo icon tray khi app start, menu gồm "Hiện ứng dụng" và "Thoát hẳn" | BE | 3 | N-01 | `go build ./...` qua; unit test callback menu dùng mock/interface (không cần icon thật hiện ra) — "Thoát hẳn" gọi đúng hàm thoát, "Hiện ứng dụng" gọi đúng hàm khôi phục cửa sổ (verify thật icon tray để riêng, ghi chú cần máy thật) |
| ✅ T-02 | Override sự kiện đóng cửa sổ: cấu hình `OnBeforeClose` trong `options.App` (`app/core/app.go`) — khi người dùng bấm nút X, gọi `runtime.WindowHide` thay vì để Wails thoát app mặc định; app chỉ thoát thật khi chọn "Thoát hẳn" từ tray (T-01) gọi `runtime.Quit` | BE | 2 | T-01 | Unit test: giả lập callback `OnBeforeClose` → trả về giá trị chặn đóng cửa sổ mặc định + gọi đúng hàm ẩn cửa sổ; gọi hành động "Thoát hẳn" → đúng hàm `Quit` được gọi (không gọi `WindowHide`) |
| ✅ T-03 | Click "Hiện ứng dụng" trên tray (T-01) hoặc double-click icon → gọi `runtime.WindowShow` + `WindowUnminimise` khôi phục đúng cửa sổ đang ẩn | BE | 1 | T-01, T-02 | Unit test: gọi hàm xử lý click tray → đúng 2 hàm runtime được gọi theo thứ tự hợp lý, không lỗi khi cửa sổ đã đang hiện sẵn (gọi lại không crash) |
| ✅ T-04 | Theo dõi trạng thái ẩn/hiện cửa sổ (field trong `App` struct hoặc package `internal/tray`) + móc vào cuối luồng `SendMessage` (M-08, và cả nhánh tool-calling `P-05` nếu làn `P` đã xong): khi trả lời đã hoàn tất hẳn (không phải đang stream dở) **và** cửa sổ đang ở trạng thái ẩn → phát sự kiện nội bộ kèm `conversationID` + đoạn preview nội dung trả lời (cắt ngắn, không lộ toàn bộ nội dung nhạy cảm trong thông báo) | BE | 3 | T-02, M-08 | Unit test: `SendMessage` hoàn tất khi cửa sổ đang ẩn → sự kiện nội bộ được phát đúng 1 lần kèm đúng `conversationID`/preview; khi cửa sổ đang hiện → không phát sự kiện (tránh thông báo thừa khi người dùng đang nhìn thấy câu trả lời) |
| ✅ T-05 | Gửi OS notification: thêm thư viện thông báo gốc cross-platform (vd `gen2brain/beeep`) trong `internal/notify`, lắng nghe sự kiện từ `T-04` để hiển thị tiêu đề (tên phiên) + preview; xử lý callback khi người dùng click vào notification → gọi `runtime.WindowShow`/`WindowUnminimise` (tái dùng T-03) rồi phát event IPC `FOCUS_CONVERSATION` (hợp đồng mới trong `events.go`/`events.ts`) kèm `conversationID` cho FE | BE | 3 | T-04, T-03 | `go build ./...` qua; `vue-tsc --noEmit` qua (hợp đồng event mới); unit test: nhận sự kiện nội bộ → gọi đúng hàm hiển thị notification với đúng nội dung; giả lập click notification → đúng thứ tự gọi khôi phục cửa sổ rồi phát event `FOCUS_CONVERSATION` |
| ✅ T-06 | FE: composable `useFocusConversation.ts` lắng nghe event `FOCUS_CONVERSATION` (T-05), tự động chuyển route/active conversation đúng phiên trong `HoiDapView.vue`/`useChat.ts` khi nhận được | FE | 2 | T-05 (hđ) | Unit test (`vitest`): phát event `FOCUS_CONVERSATION` với `conversationID` mẫu → state active conversation của `useChat` chuyển đúng sang phiên đó |
| ✅ T-07 | FE: thêm tuỳ chọn bật/tắt "Thông báo khi có câu trả lời mới" trong tab Cài đặt (tái dùng pattern toggle đã có ở `Settings.dc.html`/`Plugins.dc.html`), lưu vào `app_settings` (giống pattern `system_prompt` ở `S-06`); khi tắt, `T-05` không gửi notification | BE+FE | 2 | T-05, S-06 (hđ) | Bật/tắt tuỳ chọn → lưu đúng giá trị trong DB; tắt tuỳ chọn và giả lập điều kiện phát notification (T-04/T-05) → không có notification nào được gửi |

## 6b. Làn mới: `H` — Sửa lỗi tiêu đề hội thoại

| Làn | Phạm vi | Dựa theo |
| --- | --- | --- |
| `H` — Fix tiêu đề | Sửa lỗi tiêu đề phiên hội thoại trong "Lịch sử hội thoại" bị hiển thị sai (vỡ ký tự có dấu / lộn xộn) do logic đặt tiêu đề tự động từ câu hỏi đầu tiên | Ghi chú trong `lo-trinh.md` mục `R-15` (phát hiện lỗi phụ lúc làm R-15, tách thành hạng mục riêng khi xác nhận là lỗi thật); bug report người dùng |

**Vì sao cần làn này**: `SaveMessage` (`app/core/app.go`) khi tạo conversation mới lấy tiêu đề bằng `title := content; if len(title) > 80 { title = title[:80] }` — cắt chuỗi theo **byte** trong khi tiếng Việt có dấu là UTF-8 đa-byte, nên cắt rơi giữa ký tự có dấu → tiêu đề hiển thị ký tự vỡ/thay thế (`�`) ở cuối. Ngoài ra không trim khoảng trắng/xuống dòng trước khi cắt, câu hỏi nhiều dòng làm tiêu đề lẫn ký tự xuống dòng.

**Quy ước file riêng cho làn `H`**:

| Chỗ | Cách tránh |
| --- | --- |
| `app/core/app.go` (hàm `SaveMessage`) | Chỉ sửa đúng đoạn sinh `title`, không đụng logic lưu message/luồng `SendMessage` khác |

| Mã | Hạng mục | Phạm vi | Giờ | Phụ thuộc | Tiêu chí xong |
| --- | --- | --- | --- | --- | --- |
| ✅ H-01 | Sửa `SaveMessage` (`app/core/app.go`): trim khoảng trắng/xuống dòng đầu-cuối nội dung câu hỏi trước khi làm tiêu đề; cắt theo **rune** (`[]rune(content)`, không cắt theo byte) khi vượt quá độ dài giới hạn (giữ nguyên ngưỡng 80 ký tự), tránh vỡ ký tự UTF-8 đa-byte (tiếng Việt có dấu) | BE | 1 | — | Unit test (`history`/`app_test.go`): câu hỏi tiếng Việt có dấu dài hơn 80 ký tự → tiêu đề cắt đúng 80 ký tự hiển thị được (không còn byte lỗi/`�`), không vỡ ở ranh giới ký tự có dấu cuối cùng; câu hỏi có khoảng trắng/xuống dòng ở đầu/cuối → tiêu đề đã trim sạch |
| ✅ H-02 | `HoiDapView.vue` đang hard-code tiêu đề khung chat ("Tóm tắt báo cáo Q4", còn sót từ prototype) — đổi sang hiện đúng tiêu đề hội thoại đang mở, lấy từ `historyItems` (đã có `title` từ BE, `H-01`); hội thoại mới chưa lưu thì hiện tiêu đề mặc định | FE | 1 | H-01 (hđ) | Mở 1 hội thoại bất kỳ trong "Lịch sử hội thoại" → tiêu đề khung chat đúng tiêu đề hội thoại đó; tạo hội thoại mới gửi câu hỏi đầu tiên → tiêu đề khung chat đổi đúng theo tiêu đề vừa sinh; `vitest run` qua |

## 6c. Làn mới: `G` — Sửa lệch giao diện so với prototype (regression sau R-15)

| Làn | Phạm vi | Dựa theo |
| --- | --- | --- |
| `G` — Fix layout R-15 | Sửa các lệch giao diện phát sinh sau khi `R-15` (lộ trình v1) tách "Lịch sử hội thoại"/nav lên cấp `AppShell`: cột "File trong phiên này" bị bỏ quên thành cột riêng, "Lịch sử hội thoại" hiện nhầm ở màn Cài đặt, layout màn Cài đặt chưa khớp prototype | `prototype/Main.dc.html`, `prototype/Settings.dc.html`; bug report người dùng kèm ảnh chụp app thật |

**Vì sao cần làn này**: `R-15` gom "Lịch sử hội thoại" + nav lên `AppShell.vue` cho hiện xuyên suốt mọi màn (đúng ý đồ ban đầu), nhưng để lại 2 hệ quả không đúng ý: (1) `HoiDapView.vue` vẫn giữ `<aside class="sora-hoi-dap__sidebar">` riêng cho "File trong phiên này" thành cột thứ 3 độc lập, trong khi prototype gộp chung 1 cột sidebar duy nhất (nav+file+lịch sử); (2) "Lịch sử hội thoại" ở `AppShell.vue` hiện không điều kiện theo route nên lộ cả ở màn Cài đặt — nay theo yêu cầu người dùng, chỉ nên hiện ở màn Hỏi đáp.

**Quy ước file riêng cho làn `G`**:

| Chỗ | Cách tránh |
| --- | --- |
| `app/ui/src/components/AppShell.vue` | Chỉ sửa điều kiện hiển thị khối "Lịch sử hội thoại" theo route, không đổi logic `useConversationHistory` |
| `app/ui/src/views/HoiDapView.vue`, SCSS liên quan | Gộp/bỏ `<aside class="sora-hoi-dap__sidebar">`, không đụng logic chat/IPC khác |
| `app/ui/src/views/CaiDatView.vue`, SCSS liên quan | Chỉ chỉnh layout/kích thước, không đổi logic form/kết nối |

| Mã | Hạng mục | Phạm vi | Giờ | Phụ thuộc | Tiêu chí xong |
| --- | --- | --- | --- | --- | --- |
| ✅ G-01 | Bỏ cột `<aside class="sora-hoi-dap__sidebar">` ("File trong phiên này") trong `HoiDapView.vue` — không còn là cột riêng che diện tích khung chat; nếu vẫn cần hiển thị file đính kèm của phiên, gộp vào đúng 1 cột sidebar chung (`AppShell.vue`, dưới "Lịch sử hội thoại" hoặc theo đúng vị trí prototype), không tạo cột thứ 3 | FE | 2 | — | So khớp bằng mắt với `Main.dc.html`: khung Hỏi đáp chỉ còn 2 cột (sidebar chung + khung chat), không còn cột "File trong phiên này" độc lập; `vitest run` qua (cập nhật test layout nếu có) |
| ✅ G-02 | Sửa `AppShell.vue:71`: bọc khối "Lịch sử hội thoại" trong điều kiện route hiện tại là `/hoi-dap` (ẩn hẳn khối, không chỉ ẩn bằng CSS) khi ở màn khác (`/cai-dat`...) | FE | 1 | — | Mở màn Cài đặt → không còn thấy khối "Lịch sử hội thoại" trong sidebar; quay lại Hỏi đáp → hiện lại đúng như cũ; `vitest run` qua (test route-aware hiển thị) |
| ✅ G-03 | Soát lại `CaiDatView.vue` so với `Settings.dc.html`: layout 1 cột nội dung full chiều cao, `max-width`/padding khớp prototype, khối "Kết nối đã lưu" đúng dạng card viền nhấn cho kết nối mặc định (không phải bảng) như prototype gốc; sửa phần lệch thực tế phát hiện lúc code (chiều rộng available sau khi G-01/G-02 đổi layout có thể ảnh hưởng) | FE | 2 | G-01, G-02 | So khớp bằng mắt với `Settings.dc.html`: khung nội dung Cài đặt chiếm đúng tỉ lệ còn lại sau sidebar chung, không còn khoảng trắng lệch bất thường do cột thừa; `vitest run` qua |

## 7. Làn mới: `K` — Crawl URL trong Hỏi đáp

| Làn | Phạm vi | Dựa theo |
| --- | --- | --- |
| `K` — Crawl URL | Khi câu hỏi của người dùng chứa một URL, tự động tải nội dung trang web đó về, trích phần nội dung chính, chuyển sang Markdown, dùng làm dữ liệu tham khảo để trả lời câu hỏi — tương tự luồng "nạp file" của làn `F`/`D`/`A` nhưng nguồn là trang web thay vì file tải lên | Yêu cầu nghiệp vụ mới; tái dùng pattern parser→convert→inject-prompt của `F`/`D`/`A-07`, và `sora-markdown-preview`/`sora-tabs` của làn `V` |

**Vì sao cần làn này**: hiện tại `SendMessage` (M-08) chỉ trả lời dựa trên kiến thức model + file đã nạp (làn `F`/`D`/`A`); chưa có cách lấy nội dung một trang web bất kỳ người dùng dán link vào câu hỏi.

**Phụ thuộc vào lộ trình v1**: `M-08` (gọi LLM), `M-09` (system prompt), `A-07` (khối chống prompt injection cho dữ liệu ngoài) phải `✅` trước khi bắt đầu. `V-01` (component `sora-markdown-preview`) nên xong trước `K-06` để tái dùng UI, không bắt buộc cho các mục BE.

**Rủi ro cần lưu ý** (SSRF/an toàn mạng — xem thêm pattern allowlist domain ở `P-04`):

- Trang web là nguồn dữ liệu người dùng không kiểm soát được (khác file tải lên nhưng cùng mức tin cậy thấp) → bắt buộc bọc theo pattern `A-07` trước khi đưa vào prompt.
- Request crawl phải chặn gọi tới IP nội bộ/loopback/link-local (SSRF) — ứng dụng desktop chạy trên máy người dùng nên nguy cơ là truy cập tài nguyên mạng nội bộ của chính máy đó.
- Giới hạn kích thước tải về + timeout để tránh treo app khi gặp trang quá lớn hoặc không phản hồi.

**Quy ước file riêng cho làn `K`**:

| Chỗ | Cách tránh |
| --- | --- |
| `app/core/internal/webcrawl/` (mới) | Package riêng cho fetch + extract + convert, không sửa `internal/parser`/`internal/converter` (dành cho file) |
| `app/core/database/migrations/` | Chỉ thêm file migration mới (`web_pages`), không sửa migration làn khác |
| `app/ui/src/views/HoiDapView.vue`, `useChat.ts` | Chỉ thêm nhánh phát hiện URL + hiển thị khối crawl, không sửa logic file/markdown đã có (D-05/V-02/V-03) |

| Mã | Hạng mục | Phạm vi | Giờ | Phụ thuộc | Tiêu chí xong |
| --- | --- | --- | --- | --- | --- |
| ✅ K-01 | Hợp đồng: regex/hàm nhận diện URL `http(s)://` hợp lệ trong câu hỏi (`internal/webcrawl` phía BE dùng khi ghép vào `SendMessage`; phía FE chỉ cần biết tên sự kiện/field nếu cần hiện UI riêng — không bắt buộc field mới trong `types.go`/`types.ts` nếu tái dùng đúng field `content` của message) | N (hợp đồng) | 1 | M-08 (hđ) | Unit test hàm nhận diện URL: khớp đúng `http://`/`https://` hợp lệ, không khớp chuỗi không phải URL (vd domain không có scheme, email) |
| ✅ K-02 | Fetcher: `internal/webcrawl` gọi HTTP GET tới URL (K-01) với timeout cấu hình được, giới hạn kích thước response (đọc vượt ngưỡng thì dừng và báo lỗi rõ ràng), chặn SSRF — chỉ cho `http`/`https`, resolve DNS rồi chặn IP loopback/private/link-local trước khi connect | BE | 3 | K-01 | Unit test (mock HTTP server local): fetch thành công trả đúng nội dung; vượt kích thước giới hạn → lỗi rõ ràng, không đọc hết response; URL trỏ tới loopback/private IP (giả lập resolver) → bị chặn, không gọi request thật |
| ✅ K-03 | Extractor: parse HTML (K-02) → trích tiêu đề + nội dung chính (bỏ `script`/`style`/`nav`/`footer`/quảng cáo) → convert sang Markdown cơ bản (heading/đoạn/list), dùng thư viện parse HTML (vd `golang.org/x/net/html` hoặc `goquery`) | BE | 3 | K-02 | `internal/webcrawl/extract.go`; unit test với HTML mẫu (có nav/footer/script rác) → output Markdown chỉ còn tiêu đề + nội dung chính, không còn thẻ HTML |
| ✅ K-04 | Cache: migration bảng `web_pages` (`url`, `title`, `md_content`, `fetched_at`); hàm `GetOrCrawl(url)` — trả cache nếu còn trong TTL cấu hình được, crawl mới (K-02+K-03) nếu chưa có/đã hết hạn | BE | 2 | K-03, N-02 (hđ) | Unit test: crawl lần đầu ghi cache; gọi lại trong TTL đọc cache không crawl lại (đếm số lần gọi fetcher); hết TTL → crawl lại |
| ✅ K-05 | Ghép vào luồng `SendMessage` (M-08): câu hỏi chứa URL (K-01) → `GetOrCrawl` (K-04) → bọc nội dung theo khối chống prompt-injection (tái dùng hàm dựng khối của `A-07`, nhãn nguồn là URL thay vì tên file) → ghép vào `chatHistory` → gọi LLM; lỗi fetch/crawl (timeout, bị chặn SSRF, HTTP lỗi) → trả lời bằng thông báo lỗi rõ ràng cho người dùng, không crash, không gọi LLM với dữ liệu rỗng; `ProcessingSteps` hiện bước "Đang tải nội dung trang web" | BE | 3 | K-02, K-03, K-04, M-08, M-09 (hđ), A-07 (hđ) | Unit test: câu hỏi có URL + mock crawl thành công → model nhận được nội dung trang trong khối dữ liệu tham khảo (không lẫn vào message `role:"system"`); mock crawl lỗi → trả lời lỗi rõ ràng, `SendMessage` không panic |
| ✅ K-06 | FE: khi câu trả lời có kèm nội dung crawl (K-05), hiện khối "Nội dung đã lấy từ `<url>`" tái dùng `sora-markdown-preview` + toggle preview/mã nguồn (pattern `sora-tabs` của `V-03`) giống khối markdown file (V-02/V-03), không tạo component mới | FE | 2 | K-05, V-01 (hđ), V-03 (hđ) | Hỏi kèm 1 URL mẫu (mock IPC) → khối trả lời hiện nội dung đã render + toggle xem mã nguồn hoạt động đúng như khối markdown file; `vitest run` qua |

**Bổ sung sau khi phát hiện crawl không hoạt động với nhiều trang thật** (đã kiểm chứng: `fetch.go` không set `User-Agent`, Go mặc định gửi `Go-http-client/1.1` → nhiều site như Wikipedia trả về `403` thẳng; test cùng URL với `User-Agent` trình duyệt thật → `200` OK). Research cách ChatGPT browsing/Perplexity/Readwise-Pocket xử lý fetch 1 trang do người dùng dán link: UA giống trình duyệt thật giải quyết phần lớn case chặn bot; trang SPA (React/Vue, HTML thô rỗng) không fetch tĩnh trích được — chấp nhận giới hạn, báo lỗi rõ ràng thay vì âm thầm trả nội dung rỗng; trích nội dung chính dùng thuật toán kiểu Mozilla Readability (chấm điểm mật độ text) chính xác hơn tìm cứng `main`/`article`/`body`. Headless browser (Playwright/Puppeteer) để render SPA nằm **ngoài phạm vi** — cần bundle Chromium runtime vào app desktop người dùng cài, quá nặng cho 1 tính năng phụ.

| Mã | Hạng mục | Phạm vi | Giờ | Phụ thuộc | Tiêu chí xong |
| --- | --- | --- | --- | --- | --- |
| ✅ K-07 | Set `User-Agent` giống trình duyệt thật (vd Chrome trên Windows) + header `Accept`/`Accept-Language` cho request trong `internal/webcrawl/fetch.go` | BE | 1 | K-02 | Unit test (mock HTTP server local) kiểm tra request gửi đi có đúng header `User-Agent`/`Accept`/`Accept-Language`; crawl thử URL thật trước đây bị `403` (vd Wikipedia) → `200`, có nội dung |
| ✅ K-08 | Ngưỡng nội dung quá ngắn sau `ExtractMarkdown` (K-03): nếu Markdown trích được dưới ngưỡng ký tự cấu hình được (vd 200) → trả lỗi rõ ràng "trang này cần JavaScript để hiển thị nội dung, không crawl được" thay vì coi là thành công với nội dung gần rỗng; lỗi này được `buildURLContextMessages`/`SendMessage` (K-05) hiển thị cho người dùng giống các lỗi crawl khác | BE | 1 | K-03, K-05 (hđ) | Unit test: HTML mẫu dạng SPA rỗng (chỉ có `<div id="root"></div>`) → `ExtractMarkdown`/hàm kiểm ngưỡng trả lỗi rõ ràng, không trả `(title, md, nil)` với `md` gần rỗng; HTML bài viết bình thường vẫn qua ngưỡng, không bị báo lỗi nhầm |
| ✅ K-09 | Nâng cấp `extractBlocks` (K-03) sang thuật toán kiểu Readability: chấm điểm mật độ text/thẻ (ưu tiên node có nhiều đoạn văn dài, phạt node có nhiều link/thẻ con là list điều hướng) để chọn đúng vùng nội dung chính, thay vì chỉ tìm cứng thẻ đầu tiên khớp `main`/`article`/`body` — giữ nguyên `skippedTags`/convert heading/list hiện có, chỉ đổi cách chọn `root` | BE | 3 | K-03 | Unit test với HTML mẫu có nhiều khối giống nội dung (sidebar nhiều link ngắn, nav lặp lại) xen giữa bài viết thật — thuật toán mới chọn đúng vùng bài viết chính, không bị sidebar/nav có vẻ giống `article` đánh lừa; toàn bộ test cũ của `K-03` vẫn qua |

## 6d. Làn mới: `V2` — Content message có cấu trúc (thay marker-in-text)

| Làn | Phạm vi | Dựa theo |
| --- | --- | --- |
| `V2` — Content có cấu trúc | `V-06` nhận diện file kết quả bằng cách chèn 1 chỉ báo dạng text (`<!--sora-file:...-->`) vào cuối `content` (string thô) rồi regex tách ra — vẫn là "đoán" dựa trên text, dễ vỡ nếu model chèn sai vị trí/định dạng, và không mở rộng được cho nhiều khối (vd 2 file trong 1 câu trả lời). Đổi cột `content` của bảng `messages` sang lưu JSON có cấu trúc: mảng block `{type: "text"\|"file", content, filename?}` — BE parse/validate trực tiếp từ JSON LLM trả về (không còn regex trên text), FE render theo từng block thay vì 1 string | Yêu cầu từ người dùng sau khi dùng thử `V-06`: muốn nguồn dữ liệu đáng tin hơn marker-in-text |

**Vì sao cần làn này**: `V-06` đã thay heuristic đoán theo câu hỏi (V-05) bằng chỉ báo text ở BE, nhưng chỉ báo đó vẫn nằm lẫn trong text trả lời, phải parse bằng regex (dễ sai khi model thêm khoảng trắng/nội dung thừa sau marker, không hỗ trợ nhiều file trong 1 câu trả lời). Lưu `content` dạng JSON có cấu trúc giải quyết tận gốc: mỗi khối (text thường / file) là 1 phần tử rõ ràng, không cần đoán qua text nữa.

**Rủi ro cần lưu ý**:

- **Di trú dữ liệu cũ**: các message đã lưu trước đây có `content` là plain string (hoặc string kèm marker `<!--sora-file:...-->` từ `V-06`) — phải đọc được cả định dạng cũ lẫn mới (migrate-on-read hoặc migration chuyển đổi 1 lần), không được vỡ hội thoại cũ.
- **LLM phải trả về đúng JSON theo schema** thay vì text tự do — rủi ro model không tuân theo cấu trúc JSON (tương tự rủi ro marker ở `V-06`, nhưng JSON sai cấu trúc khó "đoán khoan dung" hơn text) → cần fallback: JSON không parse được thì coi toàn bộ response là 1 block `text` duy nhất.
- Mọi chỗ đang xử lý `message.content` như string thô (ước lượng token, convHistory gửi lại LLM, tìm kiếm/lọc lịch sử...) đều phải cập nhật theo cấu trúc mới.

**Quy ước file riêng cho làn `V2`**: `app/core/database/migrations/` chỉ thêm 1 migration mới (không sửa migration cũ); `app/core/internal/history/` sửa đọc/ghi `content`; `pkg/types/types.go` ↔ `shared/types.ts` thêm type block mới; FE `HoiDapView.vue` đổi phần render bong bóng chat sang lặp theo block.

| Mã | Hạng mục | Phạm vi | Giờ | Phụ thuộc | Tiêu chí xong |
| --- | --- | --- | --- | --- | --- |
| ✅ V2-01 | Thiết kế + migration: định nghĩa type `MessageBlock{Type: "text"\|"file", Content string, FileName string}`, `content` lưu `[]MessageBlock` dạng JSON string trong cột `content` hiện có (không đổi tên cột, không cần migration schema vì cột đã là TEXT) — viết hàm `ParseMessageContent`/`SerializeMessageContent` ở `internal/history`, đọc được cả: JSON block mới, plain string cũ (coi là 1 block `text`), string có marker `<!--sora-file:...-->` cũ (V-06, coi là 2 block: `text` + `file`) | BE | 2 | V-06 | Unit test `ParseMessageContent`: input JSON block hợp lệ → parse đúng mảng block; input plain string cũ → trả về `[{type:"text", content: <nguyên văn>}]`; input string có marker cũ → trả về 2 block đúng tên file/nội dung |
| ✅ V2-02 | Đổi `fileMarkerInstruction` (V-06) sang yêu cầu LLM trả lời đúng JSON mảng block theo schema trên thay vì chèn marker text; `SendMessage` parse JSON từ response LLM (dùng `ParseMessageContent`, có fallback JSON lỗi → 1 block text), serialize lại bằng `SerializeMessageContent` trước khi `SaveMessage`; `ChatReply`/`Message` trả `blocks []MessageBlock` thay cho `content string` đơn (giữ `content` là bản text gộp các block `text` để không vỡ chỗ đang dùng, thêm field mới `blocks`) | BE | 3 | V2-01 | Hỏi LLM tạo file → response JSON đúng 2 block (text dẫn + file); `ChatReply.Blocks` đúng cấu trúc; response JSON sai định dạng (giả lập) → fallback đúng 1 block text, không lỗi/crash; `go test` qua |
| ✅ V2-03 | FE: `HoiDapView.vue` đổi phần render bong bóng chat trả lời của AI sang lặp qua `m.blocks` — block `text` render markdown như cũ, block `file` hiện file chip + mở panel (tái dùng UI của `V-05`/`V-06`, bỏ hẳn `generatedFile`/`extractGeneratedFile`); hội thoại cũ chỉ có `content` (chưa có `blocks`) vẫn hiển thị đúng (FE tự suy ra 1 block `text` khi `blocks` rỗng) | FE | 3 | V2-02 | Mở hội thoại cũ (trước `V2`, chỉ có `content`) → hiện đúng như trước (text hoặc chip tuỳ dữ liệu cũ); hỏi mới sau khi có `V2` → nhiều block render đúng thứ tự, nhiều file trong 1 câu trả lời đều hiện chip riêng; `vitest run` qua |

## 7b. Làn mới: `L` — Log request/response gửi LLM

| Làn | Phạm vi | Dựa theo |
| --- | --- | --- |
| `L` — Log LLM | Ghi lại toàn bộ request (messages, model, params) và response (nội dung, lỗi nếu có) của mỗi lần gọi LLM (`llm.Chat`/`llm.ChatStream`) ra file log riêng trên máy người dùng, phục vụ debug (model không tuân theo prompt, lỗi provider...) mà không cần sửa code/thêm log tạm | Nhu cầu debug thực tế khi thi công `V-06` (kiểm tra model có nhận đúng system prompt/chỉ báo hay không phải soi qua network inspector của LM Studio) |

**Vì sao cần làn này**: hiện không có cách nào xem lại chính xác request/response đã gửi/nhận với LLM sau khi app đã đóng — mỗi lần debug phải tự thêm `fmt.Println`/log tạm rồi xoá đi.

**Quy ước file riêng cho làn `L`**: chỉ thêm 1 file mới `app/core/internal/llm/logger.go` (hoặc tương đương) bọc quanh `Chat`/`ChatStream` đã có trong `internal/llm/llm.go` — không sửa logic gọi API hiện tại, không tạo package riêng.

| Mã | Hạng mục | Phạm vi | Giờ | Phụ thuộc | Tiêu chí xong |
| --- | --- | --- | --- | --- | --- |
| ✅ L-01 | Ghi log mỗi lần gọi `llm.Chat`/`llm.ChatStream`: 1 dòng JSON/file con theo timestamp gồm request (toàn bộ `messages`, model, base URL) và response (nội dung đầy đủ hoặc lỗi) vào thư mục log của app (cạnh SQLite, theo `os.UserConfigDir`/tương đương đã dùng cho DB) — mặc định luôn bật (không cần bật/tắt qua Cài đặt, giữ đơn giản); không log secret ngoài những gì đã gửi cho LLM | BE | 2 | M-08 (hđ) | Gọi `SendMessage` bất kỳ → log mới xuất hiện trong thư mục log, chứa đúng toàn bộ messages đã gửi + response nhận được; `go test` qua |

## 7c. Làn mới: `PG` — Phân trang tin nhắn hội thoại

| Làn | Phạm vi | Dựa theo |
| --- | --- | --- |
| `PG` — Phân trang tin nhắn | `GetConversation` hiện tải toàn bộ message của hội thoại trong 1 lần — hội thoại dài sẽ chậm/tốn bộ nhớ. Đổi sang tải 20 message gần nhất khi mở hội thoại (kèm loading state), tải thêm 20 message cũ hơn khi người dùng cuộn lên đầu khung chat | Yêu cầu người dùng: hiển thị loading khi chọn phiên chat + chỉ tải 20 message gần nhất mỗi lần, cuộn lên đầu thì tải tiếp |

**Vì sao cần làn này**: `GetConversation` (`app/core/app.go`) hiện gọi `history.GetConversation(id)` trả về toàn bộ `Messages` một lần, không có tham số phân trang; `HoiDapView.vue` khi mở hội thoại (`openFromHistory`) cũng không hiện trạng thái đang tải. Hội thoại càng dài (nhiều message) thì càng chậm mở và chiếm bộ nhớ không cần thiết khi người dùng thường chỉ cần xem các tin nhắn gần nhất.

**Quy ước file riêng cho làn `PG`**:

| Chỗ | Cách tránh |
| --- | --- |
| `app/core/internal/history/history.go`, `app/core/app.go` (`GetConversation`) | Chỉ thêm tham số phân trang (limit/before-id hoặc offset), không đổi hợp đồng `ConversationDetail` ngoài việc bổ sung trường phân trang |
| `app/ui/src/views/HoiDapView.vue`, `useChat.ts` | Chỉ thêm loading state + xử lý cuộn lên đầu tải thêm, không đổi logic gửi tin nhắn/stream khác |

| Mã | Hạng mục | Phạm vi | Giờ | Phụ thuộc | Tiêu chí xong |
| --- | --- | --- | --- | --- | --- |
| ✅ PG-01 | BE: `GetConversation` (`app/core/app.go`, `internal/history`) nhận thêm tham số phân trang (ví dụ `beforeMessageID int64, limit int`) — mặc định trả về **20 message gần nhất** (sắp theo thời gian, mới nhất ở cuối như hiện tại) kèm cờ/giá trị cho biết còn message cũ hơn hay không (ví dụ `HasMore bool`); giữ nguyên hành vi hiện có khi không truyền tham số phân trang là không khả thi — đổi hẳn `GetConversation` sang luôn phân trang, cập nhật mọi nơi gọi (`FE`, test) theo hợp đồng mới | BE | 2 | — | Hội thoại có trên 20 message → gọi `GetConversation` lần đầu chỉ trả về đúng 20 message gần nhất + `HasMore=true`; gọi tiếp với `beforeMessageID` của message cũ nhất đã có → trả về tối đa 20 message cũ hơn kế tiếp, đúng thứ tự; hội thoại ≤ 20 message → trả đủ toàn bộ, `HasMore=false`; `go test` qua |
| ✅ PG-02 | FE: `HoiDapView.vue`/`useChat.ts` — khi chọn 1 phiên chat (`openFromHistory`), hiện loading state (skeleton/spinner) trong lúc gọi `GetConversation`, thay khung chat trống; sau khi tải xong hiện đúng 20 message gần nhất (theo `PG-01`). Khi người dùng cuộn lên **đầu** khung chat và còn message cũ hơn (`HasMore`), tự động gọi tải tiếp 20 message kế tiếp, nối vào đầu danh sách, giữ nguyên vị trí cuộn hiện tại (không bị nhảy xuống/lên) | FE | 3 | PG-01 | Mở hội thoại dài → thấy loading rồi mới hiện tin nhắn; cuộn lên đầu khung chat → tự động tải thêm 20 message cũ hơn, vị trí cuộn không nhảy; hội thoại đã tải hết (`HasMore=false`) → cuộn lên đầu không gọi thêm API; `vitest run` qua |

## 7d. Làn mới: `RM` — Bỏ tính năng Chỉ số nổi bật

| Làn | Phạm vi | Dựa theo |
| --- | --- | --- |
| `RM` — Bỏ Chỉ số nổi bật | Gỡ bỏ hoàn toàn tính năng "Chỉ số nổi bật" (AI tự động phân tích 3-5 chỉ số từ file `.md` đã convert, hiện ở panel bên phải khung Hỏi đáp) — cả BE lẫn FE | Yêu cầu người dùng: bỏ tính năng Chỉ số nổi bật |

**Vì sao cần làn này**: người dùng không còn muốn dùng tính năng này; gỡ bỏ để giảm diện tích mã nguồn/nguy cơ bảo trì, không cần giữ lại dù đã hoàn thiện (`A-06`).

**Phạm vi thực tế cần gỡ** (rà theo mã nguồn hiện có):

| Chỗ | Việc cần làm |
| --- | --- |
| `app/core/app.go` (`AnalyzeHighlights`) | Xoá hàm + method binding IPC liên quan |
| `app/core/internal/analysis/highlight.go` | Xoá file (prompt/parse chỉ số nổi bật); giữ nguyên các hàm khác của `internal/analysis` (chunk, reference block...) không liên quan |
| `app/core/pkg/types/types.go` | Xoá `HighlightResult`/type liên quan, mirror xoá ở `app/ui/src/shared/types.ts` |
| `app/ui/src/composables/useHighlights.ts`, `useInsightPanel.ts` | Xoá file (không còn dùng); nếu `useInsightPanel.ts` còn được panel file-view (`V-05`/`V-07`) dùng chung, chỉ xoá phần logic highlight, giữ lại phần mở/đóng panel chung cho file |
| `app/ui/src/views/HoiDapView.vue` | Xoá nút "Chỉ số nổi bật"/khối hiển thị card chỉ số, xoá logic gọi `AnalyzeHighlights`; **giữ nguyên** panel bên phải dùng cho xem nội dung file (`V-05`/`V-07`) — chỉ bỏ nhánh "Chỉ số nổi bật" của panel dùng chung đó, không xoá cả panel |
| `app/ui/src/views/HoiDapView.spec.ts` | Xoá test liên quan "Chỉ số nổi bật", giữ nguyên test khác (file chip, resize panel...) |

| Mã | Hạng mục | Phạm vi | Giờ | Phụ thuộc | Tiêu chí xong |
| --- | --- | --- | --- | --- | --- |
| ✅ RM-01 | Gỡ bỏ toàn bộ tính năng "Chỉ số nổi bật" theo phạm vi ở trên (BE: `AnalyzeHighlights`, `internal/analysis/highlight.go`, type `HighlightResult`; FE: `useHighlights.ts`, nút/khối hiển thị trong `HoiDapView.vue`, mirror type trong `shared/types.ts`) — panel bên phải vẫn hoạt động bình thường cho xem nội dung file (không đụng `V-05`/`V-07`) | BE+FE | 3 | — | Không còn nút/khối "Chỉ số nổi bật" nào trong giao diện Hỏi đáp; mở file `.md` xem nội dung (file chip, resize panel) vẫn hoạt động đúng như trước; `go build`/`go test ./...` và `vue-tsc`/`vitest run` đều qua, không còn tham chiếu nào tới `AnalyzeHighlights`/`HighlightResult`/`useHighlights` trong mã nguồn |

## 7e. Làn mới: `LG` — Logo & mô tả ứng dụng

| Làn | Phạm vi | Dựa theo |
| --- | --- | --- |
| `LG` — Logo & mô tả ứng dụng | Thay icon mặc định (Wails placeholder) bằng logo thật của app ở mọi nơi hiển thị (icon ứng dụng trên start bar/taskbar/dock, icon system tray, icon trong cửa sổ app); viết mô tả ứng dụng thật thay cho placeholder hiện có | Yêu cầu người dùng: bổ sung logo + mô tả cho app |

**Hiện trạng** (rà theo mã nguồn):

| Chỗ | Hiện tại |
| --- | --- |
| `app/core/build/appicon.png`, `build/windows/icon.ico`, `build/darwin/icons.icns`, `build/darwin/dmg-*` | Icon mặc định do `wails3 init` sinh ra, chưa thay logo thật — dùng cho icon ứng dụng (taskbar/dock/start bar, title bar cửa sổ) |
| `app/core/internal/tray/tray.go` (`Run`) | `systray.AddMenuItem`/`systray.Run` chưa từng gọi `systray.SetIcon(...)` — icon tray hiện là icon trắng/mặc định của thư viện `energye/systray`, chưa gắn logo app |
| `app/core/build/config.yml` (`description`, `comments`) | `description: "Sora Agent Studio"` (chỉ lặp lại tên, không phải mô tả thật), `comments: "Some Product Comments"` (placeholder mẫu chưa sửa) |

| Mã | Hạng mục | Phạm vi | Giờ | Phụ thuộc | Tiêu chí xong |
| --- | --- | --- | --- | --- | --- |
| LG-01 | Thay icon ứng dụng (start bar/taskbar/dock + title bar cửa sổ): cập nhật `build/appicon.png` (1024×1024), `build/windows/icon.ico`, `build/darwin/icons.icns`/`dmg-file-icon.icns`/`dmg-file-icon.png` bằng logo thật của app (file nguồn do người dùng cung cấp hoặc thiết kế trong PBI này) | D (đóng gói) | 2 | — | Build Linux (`wails3 build -tags gtk3`) chạy được, cửa sổ app hiện đúng icon mới ở title bar; icon `.ico`/`.icns` đã thay file thật (không phải icon mặc định Wails), kiểm bằng `file`/mở thử ảnh xem đúng logo |
| LG-02 | Icon system tray dùng logo thật: thêm hàm nạp icon (PNG/ICO nhúng qua `//go:embed`) trong `internal/tray` và gọi `systray.SetIcon(...)` trong `Run`, dùng cùng nguồn logo với `LG-01` (thu nhỏ phù hợp kích thước tray) | BE | 1 | LG-01 | `go build -tags gtk3 ./...` qua; icon tray hiển thị đúng logo app thay vì icon mặc định/trắng (xác nhận bằng ảnh chụp `xvfb-run -a wails3 dev`) |
| LG-03 | Viết mô tả ứng dụng thật: sửa `description`/`comments` trong `build/config.yml` cho đúng với nghiệp vụ thật của app (tham khảo `docs/nghiep-vu.md` mục tổng quan) | D (đóng gói) | 1 | — | `build/config.yml` không còn placeholder "Some Product Comments"; `description` mô tả đúng chức năng app (đọc/chuyển đổi/phân tích file + hỏi đáp AI), không chỉ lặp lại tên app |

## 7f. Làn mới: `K3` — Sửa lỗi crawl URL và hiển thị JSON thô (phát hiện qua log thực tế)

| Làn | Phạm vi | Dựa theo |
| --- | --- | --- |
| `K3` — Sửa lỗi crawl & parse | 2 lỗi phát hiện khi dùng app thật với model `google/gemma-4-e2b` qua LM Studio: (1) hỏi URL `https://www.w3schools.com/html/` model trả lời "không truy cập được trang" dù `K-05`/`K-07` đã crawl; (2) một câu trả lời khác hiện nguyên JSON thô (`[{"type":"text",...}]`) trong bong bóng chat thay vì nội dung đã parse | Bug report người dùng kèm ảnh chụp UI; trace qua `logs/llm.log` |

**Trace log thực tế** (`%APPDATA%/sora-agent-studio/logs/llm.log`, dòng ghi request/response gửi LLM của `L` — Log request/response):

- Câu hỏi 1 `"Bạn có truy cập được trang https://www.w3schools.com/html/ không?"` — URL nằm giữa câu, không phải message chỉ có URL. `webcrawl.ExtractURL` (K-01) trích được URL hợp lệ dù nằm giữa câu, nhưng log không thấy nội dung trang được ghép vào context — model trả lời đúng theo kiểu "không có internet real-time", tức là **không có khối dữ liệu tham khảo nào được bơm vào `chatHistory`** cho câu này.
- Câu hỏi 2 (chỉ gửi `"https://www.w3schools.com/html/"` — URL đơn) — model vẫn trả lời y hệt "tôi không có khả năng truy cập trực tiếp...", trong khi URL thứ 3 (`vi.wikipedia.org`) gửi ngay sau đó crawl **thành công**, model trả lời đúng nội dung trang. → nghi vấn `w3schools.com` bị `K-08` (ngưỡng nội dung quá ngắn) hoặc lỗi fetch khác chặn, nhưng **lỗi không hiện cho người dùng thấy** — `SendMessage` xử lý sai đường lỗi của `buildURLContextMessages` (K-05 dự kiến trả thông báo lỗi rõ ràng) khiến UI hiện như model trả lời bình thường, không có khối "Nội dung đã lấy từ..." (K-06) và cũng không có thông báo lỗi crawl — cần log/so vết thêm tại `buildURLContextMessages`/`SendMessage` để xác định lỗi bị nuốt ở đâu (có thể do `ExtractURL` không nhận URL kèm câu dẫn tiếng Việt ở câu hỏi 1, và riêng câu hỏi 2 fetch/extract thật sự lỗi nhưng lỗi đó không tới được người dùng).
- JSON thô hiện trong bong bóng: log cho thấy model trả về đúng mảng JSON cấp ngoài hợp lệ `[{"type":"text","content":"...", "filename":"response.md"}]`, nhưng giá trị của field `content` bên trong lại là **một khối markdown code-fence chứa JSON lồng** (model tự bọc 2 lớp JSON do nhầm lẫn giữa hướng dẫn format và nội dung trả lời). `ParseMessageContent` (V2-02) parse đúng lớp ngoài (1 block `text`), nhưng không xử lý trường hợp giá trị `content` của block đó lại trông giống JSON/code-fence lồng bên trong — nên UI hiện nguyên văn khối JSON lồng đó như một đoạn text bình thường.

| Mã | Hạng mục | Phạm vi | Giờ | Phụ thuộc | Tiêu chí xong |
| --- | --- | --- | --- | --- | --- |
| ✅ K3-01 | Rà lại `ExtractURL` (K-01): xác nhận có nhận diện đúng URL khi nằm giữa câu tiếng Việt (không chỉ khi message chỉ có URL); nếu đã đúng, thêm log debug tạm thời (hoặc test) xác nhận `buildURLContextMessages` có được gọi cho câu hỏi dạng "Bạn có truy cập được trang `<url>` không?" | BE | 1 | K-01, K-05 | Unit test: câu hỏi tiếng Việt có URL nằm giữa câu → `ExtractURL` trả `ok=true` đúng URL; nếu test đã qua từ trước, bổ sung test case email/URL kèm dấu câu cuối (`?`, `.`) để chắc không bị cắt nhầm |
| ✅ K3-02 | Rà lỗi fetch/crawl thật với `w3schools.com` (thử `wails3 dev`/unit test với HTML thật hoặc mock gần giống): xác định do `K-08` (ngưỡng nội dung ngắn) hay lỗi khác (HTTP status, timeout, block theo `robots`/Cloudflare); sửa `extractCrawledMarkdown`/`ExtractMarkdown` (K-03/K-09) nếu do thuật toán chọn sai vùng nội dung (trang w3schools có nhiều sidebar/nav dạng danh sách link, dễ đánh lừa thuật toán Readability của `K-09`) | BE | 2 | K-02, K-03, K-07, K-08, K-09 | Unit test với HTML mẫu rút gọn từ `w3schools.com/html/` (hoặc cấu trúc tương tự: sidebar menu dài + nội dung bài học ngắn) → `ExtractMarkdown` trích đúng nội dung bài học, không rơi vào ngưỡng lỗi `K-08` một cách sai; nếu trang thật sự không crawl được (chặn bot thật), xác nhận lỗi đó hiển thị đúng cho người dùng (xem `K3-03`) thay vì để model tự bịa câu trả lời |
| ✅ K3-03 | Sửa đường lỗi `buildURLContextMessages`/`SendMessage` (K-05): khi crawl lỗi (timeout, `K-08`, HTTP lỗi, SSRF-block), phải luôn trả về thông báo lỗi rõ ràng hiện cho người dùng (không được rơi vào nhánh gọi LLM bình thường khiến model tự trả lời không có ngữ cảnh, đánh lừa người dùng tưởng đã xem được trang); viết test tái hiện đúng case "crawl lỗi nhưng chatHistory vẫn được gửi đi không có cảnh báo" nếu xác nhận đây là nguyên nhân | BE | 2 | K-05, K3-02 | Unit test: mock `crawlURL` trả lỗi → `SendMessage` trả lỗi rõ ràng (không gọi `llm.ChatStream`) **hoặc** nếu nghiệp vụ muốn vẫn trả lời nhưng không có ngữ cảnh crawl thì phải kèm cảnh báo rõ trong câu trả lời/metadata cho FE hiện banner lỗi — chọn 1 trong 2 hành vi, áp dụng nhất quán, không im lặng như hiện tại |
| ✅ K3-04 | `ParseMessageContent` (V2-02, `internal/history/content.go`): khi block `text` parse được có `Content` tự nó lại khớp pattern JSON-mảng-block (có/không bọc code-fence \`\`\`json), đệ quy unwrap thêm 1 lớp để lấy đúng nội dung text thật, tránh hiện nguyên JSON lồng ra UI; đồng thời cân nhắc làm rõ hơn trong system prompt (`fileMarkerInstruction`) để giảm khả năng model yếu (vd Gemma nhỏ) tự lồng 2 lớp JSON | BE | 2 | V2-02 | Unit test: input `raw` là mảng JSON 1 phần tử `type:text` có `content` là chuỗi dạng `` ```json\n[{"type":"text","content":"..."}]\n``` `` → `ParseMessageContent` trả về block cuối cùng đã unwrap, `Content` là text thật sự, không còn ký tự `` ``` ``/`"type"` dư thừa; test cũ của `V2-02` (block hợp lệ 1 lớp, legacy marker) vẫn qua |
| ✅ K3-05 | FE: khi `SendMessage` trả lỗi crawl (K3-03), hiện banner/toast lỗi rõ ràng trong khung chat (tái dùng pattern báo lỗi hiện có, không chỉ để màn hình như đang xử lý bình thường) | FE | 1 | K3-03 | Hỏi 1 URL mock trả lỗi crawl (IPC mock) → UI hiện banner lỗi rõ ràng kèm lý do (vd "không tải được nội dung trang"), không hiện bong bóng trả lời như câu hỏi bình thường; `vitest run` qua |

## 8. Checklist tiến độ thi công

### Làn P — Plugin (Connectors & Skills)

- [ ] P-01 — Hợp đồng kiểu dữ liệu Connector/Skill/ToolCall
- [ ] P-02 — Tool-calling core trong `internal/llm.Chat`
- [ ] P-03 — Bảng `connectors` + CRUD
- [ ] P-04 — Executor connector (gọi HTTP + validate + allowlist)
- [ ] P-05 — Ghép tool-calling vào `SendMessage`
- [ ] P-06 — Bảng `skills` + lưu trữ SKILL.md
- [ ] P-07 — Nạp skill vào prompt (progressive disclosure)
- [ ] P-08 — FE màn Plugin (mock)
- [ ] P-09 — FE tab Connectors (dữ liệu thật)
- [ ] P-10 — FE tab Skills (dữ liệu thật)

### Làn W — Nâng cấp Wails v2 → v3

- [x] W-01 — Checklist migration API v2→v3
- [x] W-02 — Migrate `app/core/app.go` sang `application.New`
- [x] W-03 — Sinh lại binding FE (`wails3 generate bindings`)
- [x] W-04 — Cập nhật tài liệu (CLAUDE.md/wiki/cong-nghe.md)

### Làn U — Update App

- [x] U-01 — File `VERSION` + script đọc version
- [x] U-02 — Workflow GitHub Actions build matrix (thủ công)
- [x] U-03 — Job tạo GitHub Release đính kèm artifact
- [x] U-04 — Tích hợp package updater chính thức Wails v3 + provider GitHub Releases
- [x] U-05 — Ký + xác thực chữ ký bản phát hành (Ed25519)
- [x] U-06 — IPC/event `CheckForUpdate`/`UPDATE_AVAILABLE`
- [x] U-07 — FE banner thông báo bản cập nhật mới

### Làn V — Preview Markdown trong khung chat

- [x] V-01 — Component `sora-markdown-preview` (marked + dompurify)
- [x] V-02 — Nối vào khối markdown trong `HoiDapView.vue`
- [x] V-03 — Toggle Xem preview / Xem mã nguồn
- [x] V-04 — Bug: nút Tải file .md thiếu cho khối markdown LLM tự sinh (không qua D-05)
- [x] V-05 — Khối markdown trong chat chỉ hiện file chip gọn, nội dung đầy đủ xem ở panel bên phải
- [x] V-06 — BE gắn chỉ báo kiểu file tường minh từ LLM thay heuristic đoán ý định câu hỏi ở FE
- [x] V-07 — Panel xem file cho phép resize (kéo giãn) width

### Làn H — Sửa lỗi tiêu đề hội thoại

- [x] H-01 — Sửa cắt tiêu đề theo rune (không vỡ ký tự có dấu) + trim whitespace
- [x] H-02 — Tiêu đề khung chat theo đúng hội thoại đang mở, không còn hard-code

### Làn G — Sửa lệch giao diện so với prototype (regression R-15)

- [x] G-01 — Bỏ cột riêng "File trong phiên này" trong HoiDapView
- [x] G-02 — Ẩn "Lịch sử hội thoại" ở các màn khác Hỏi đáp
- [x] G-03 — Soát lại layout CaiDatView khớp Settings.dc.html

### Làn T — Thu gọn Tray & Thông báo

- [x] T-01 — Systray + menu Hiện ứng dụng/Thoát hẳn
- [x] T-02 — Override đóng cửa sổ → ẩn xuống tray
- [x] T-03 — Khôi phục cửa sổ từ tray
- [x] T-04 — Theo dõi trạng thái ẩn/hiện + phát sự kiện khi trả lời xong
- [x] T-05 — Gửi OS notification + xử lý click (xử lý click chỉ test bằng mock, chưa nối click OS thật — xem wiki)
- [x] T-06 — FE focus đúng phiên khi click notification
- [x] T-07 — Tuỳ chọn bật/tắt thông báo trong Cài đặt

### Làn K — Crawl URL trong Hỏi đáp

- [x] K-01 — Hợp đồng nhận diện URL trong câu hỏi
- [x] K-02 — Fetcher HTTP (timeout + giới hạn kích thước + chặn SSRF)
- [x] K-03 — Extractor HTML → Markdown (trích nội dung chính)
- [x] K-04 — Bảng `web_pages` + cache `GetOrCrawl`
- [x] K-05 — Ghép crawl vào `SendMessage` (chống prompt injection)
- [x] K-06 — FE hiện khối nội dung đã crawl (preview/mã nguồn)
- [x] K-07 — Set `User-Agent` giống trình duyệt thật cho request crawl
- [x] K-08 — Ngưỡng nội dung quá ngắn → báo lỗi rõ ràng (SPA)
- [x] K-09 — Nâng cấp extractor sang thuật toán kiểu Readability

### Làn V2 — Content message có cấu trúc (thay marker-in-text)

- [x] V2-01 — Type `MessageBlock` + parse/serialize content (đọc được định dạng cũ)
- [x] V2-02 — BE: LLM trả JSON block thay marker text, fallback khi sai định dạng
- [x] V2-03 — FE: render bong bóng chat theo `blocks`, tương thích hội thoại cũ

### Làn L — Log request/response gửi LLM

- [x] L-01 — Ghi log request/response mỗi lần gọi LLM ra file

### Làn PG — Phân trang tin nhắn hội thoại

- [x] PG-01 — BE phân trang GetConversation, mặc định 20 message gần nhất + HasMore
- [x] PG-02 — FE loading khi mở hội thoại + tải thêm khi cuộn lên đầu

### Làn RM — Bỏ tính năng Chỉ số nổi bật

- [x] RM-01 — Gỡ bỏ toàn bộ tính năng Chỉ số nổi bật (BE+FE)

### Làn LG — Logo & mô tả ứng dụng

- [ ] LG-01 — Thay icon ứng dụng (start bar/taskbar/dock + title bar cửa sổ) bằng logo thật
- [ ] LG-02 — Icon system tray dùng logo thật
- [ ] LG-03 — Viết mô tả ứng dụng thật thay placeholder

### Làn K3 — Sửa lỗi crawl URL và hiển thị JSON thô

- [x] K3-01 — Rà lại `ExtractURL` nhận URL giữa câu tiếng Việt
- [x] K3-02 — Rà lỗi fetch/crawl thật với `w3schools.com` (K-08/K-09)
- [x] K3-03 — Sửa đường lỗi crawl trong `SendMessage` không được im lặng
- [x] K3-04 — `ParseMessageContent` unwrap thêm 1 lớp JSON lồng
- [x] K3-05 — FE hiện banner lỗi rõ ràng khi crawl lỗi
