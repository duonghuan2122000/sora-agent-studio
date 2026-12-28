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

## 3. Làn mới: `U` — Update App (CD build + thông báo phiên bản mới)

| Làn | Phạm vi | Dựa theo |
| --- | --- | --- |
| `U` — Update App | Luồng CD build/publish app trên GitHub Actions (trigger thủ công), kiểm tra phiên bản mới + thông báo trong app | GitHub Actions, https://wails.io/guides/updater/ |

**Lưu ý quan trọng — khác với guide `wails.io/guides/updater`**: trang đó thuộc **Wails v3** (`github.com/wailsapp/wails/v3/pkg/updater`, phụ thuộc API `application.New`/`app.Updater` chỉ có ở v3). Theo `CLAUDE.md`/`cong-nghe.md`, dự án **giữ nguyên Wails v2** (chưa đủ lý do nâng cấp v3 — xem ghi chú ở `lo-trinh.md` mục 1), nên package updater v3 **không gắn trực tiếp được**. Các hạng mục `U-03`/`U-04` dưới đây tự xây một cơ chế tương đương (provider GitHub Releases + so sánh semver + xác thực chữ ký) lấy cảm hứng từ đúng ý tưởng của guide đó, không import package v3. Nếu sau này dự án nâng cấp hẳn lên Wails v3, có thể thay `U-03`/`U-04` bằng package chính thức.

**Phụ thuộc vào lộ trình v1**: `N-01` (scaffold Wails) phải `✅` trước khi bắt đầu; không phụ thuộc làn `P`.

**Quy ước file riêng cho làn `U`**:

| Chỗ | Cách tránh |
| --- | --- |
| `.github/workflows/release.yml` (mới) | Workflow riêng cho build/publish, không sửa workflow CI test đã có |
| `app/core/internal/updater/` | Package riêng cho logic kiểm tra/so sánh phiên bản, không sửa `internal/llm`/`internal/settings` |
| `app/ui/src/composables/useAppUpdate.ts` (mới) | Composable riêng cho state "có bản cập nhật mới", không sửa composable khác |
| `VERSION` (file mới ở root) | Nguồn phiên bản duy nhất — CI và app đều đọc từ đây, không hard-code version rải rác |

| Mã | Hạng mục | Phạm vi | Giờ | Phụ thuộc | Tiêu chí xong |
| --- | --- | --- | --- | --- | --- |
| U-01 | Thêm file `VERSION` ở root (semver, vd `0.1.0`) làm nguồn phiên bản duy nhất; script `scripts/version.sh` đọc file này, dùng trong cả CI lẫn build local (`wails build -ldflags "-X main.version=$(cat VERSION)"`) | N (hạ tầng) | 1 | N-01 | Chạy `wails build` local → binary in ra đúng version từ `VERSION` (qua lệnh `--version` hoặc log khởi động) |
| U-02 | Workflow GitHub Actions `.github/workflows/release.yml`, trigger `workflow_dispatch` (thủ công — khớp yêu cầu "khi tôi yêu cầu publish app"), input `version` (hoặc đọc từ `VERSION`); job matrix build Wails cho `windows-latest`, `macos-latest`, `ubuntu-latest` | N (CI) | 3 | U-01 | Chạy `workflow_dispatch` trên GitHub (hoặc `act`/dry-run cấu hình YAML hợp lệ qua `actionlint`) → 3 job build chạy, mỗi job tạo ra artifact binary tương ứng OS |
| U-03 | Job release: sau khi build xong cả 3 OS, tạo GitHub Release với tag `vX.Y.Z` (từ `VERSION`), đính kèm 3 artifact; publish release notes tự động từ commit log (hoặc file `CHANGELOG.md` nếu có) | N (CI) | 2 | U-02 | Chạy workflow → có 1 GitHub Release mới đúng tag, đủ 3 file đính kèm, ở trạng thái "Latest release" |
| U-04 | Checker phiên bản (`internal/updater`): gọi GitHub API `GET /repos/{owner}/{repo}/releases/latest`, parse tag thành semver, so sánh với version hiện tại của app (từ `U-01`); trả kết quả `có bản mới / không có / lỗi mạng` | BE | 2 | U-03 (hđ) | Unit test: mock response GitHub API với tag mới hơn/cũ hơn/bằng version hiện tại → checker trả đúng 3 trường hợp; lỗi mạng không làm app crash |
| U-05 | Xác thực nguồn gốc bản phát hành: khi tạo release (U-03), CI ký checksum (SHA256) của từng file đính kèm bằng khoá Ed25519 lưu trong GitHub Secrets, đính kèm file `checksums.txt.sig`; app (`internal/updater`) tải và xác thực chữ ký trước khi hiển thị link tải — không tự thực thi cài đặt tự động, chỉ xác thực để hiển thị "nguồn chính thức" | BE+N (CI) | 3 | U-04 | Unit test: checksum hợp lệ → verify pass; checksum bị sửa (giả lập tấn công) → verify fail, app không coi là bản phát hành hợp lệ |
| U-06 | IPC + event: method `CheckForUpdate()` bind cho FE gọi `internal/updater` (U-04), event `UPDATE_AVAILABLE` kèm version mới + link tải khi có bản mới; hợp đồng trong `types.go`/`types.ts`, `events.go`/`events.ts` | N (hợp đồng) + BE | 1 | U-04 | Build Go + `vue-tsc --noEmit` qua; unit test method trả đúng event khi checker báo có bản mới |
| U-07 | FE: composable `useAppUpdate.ts` gọi `CheckForUpdate` khi mở app (hoặc định kỳ), lắng nghe `UPDATE_AVAILABLE`; banner/toast thông báo "Có bản cập nhật mới vX.Y.Z" kèm nút mở link tải, dùng lại component `sora-*` sẵn có (không tạo component mới nếu đã có mẫu phù hợp trong `Components.dc.html`) | FE | 2 | U-06, C-01..C-08 (hđ) | Mở app với bản mock "có update" → banner hiện đúng version + link; đóng banner không hiện lại trong cùng phiên; `vitest run` qua |

## 4. Checklist tiến độ thi công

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

### Làn U — Update App

- [ ] U-01 — File `VERSION` + script đọc version
- [ ] U-02 — Workflow GitHub Actions build matrix (thủ công)
- [ ] U-03 — Job tạo GitHub Release đính kèm artifact
- [ ] U-04 — Checker phiên bản mới (gọi GitHub API)
- [ ] U-05 — Ký + xác thực checksum bản phát hành
- [ ] U-06 — IPC/event `CheckForUpdate`/`UPDATE_AVAILABLE`
- [ ] U-07 — FE banner thông báo bản cập nhật mới
