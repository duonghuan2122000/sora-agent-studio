# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Trạng thái hiện tại

Đây là giai đoạn **lập kế hoạch/scaffold**: `app/core`, `app/ui`, `docker`, `scripts` hiện chỉ có `.gitkeep` — chưa có code thật.

## Nguồn kiến thức: đọc wiki trước, không đọc thẳng `docs/`

Kiến thức dự án đã được biên soạn vào `wiki/` theo pattern LLM-wiki (schema: `wiki/CLAUDE.md`). **Luôn bắt đầu từ `wiki/index.md`**, chọn page liên quan rồi đọc sâu — không quét lại `docs/` hay `wiki/raw/` trừ khi page không đủ chi tiết (ví dụ cần đúng số giờ/phụ thuộc từng hạng mục trong lộ trình).

- `wiki/pages/nghiep-vu-cot-loi.md` — 4 nhóm năng lực cốt lõi (Hỏi đáp, đọc file PDF/Word/Excel, chuyển đổi sang `.md`, phân tích), luồng nghiệp vụ, ràng buộc, ngoài phạm vi, rủi ro.
- `wiki/pages/kien-truc-ky-thuat.md` — quyết định kỹ thuật: Wails (Go+Vue), tách Core/UI qua IPC, quy ước event/type dùng chung, cấu trúc `app/core`+`app/ui`, UI component/SCSS/BEM, SQLite, yêu cầu lint/test.
- `wiki/pages/moi-truong-thi-cong.md` — app nhắm Windows/macOS/Linux, nhưng các phiên Claude Code (cloud, không màn hình thật) chỉ build/test được trên Linux bằng dòng lệnh — không dựa vào thao tác tay trên GUI hay build thử Windows/macOS.
- `wiki/pages/prototype-ui.md` — 3 artboard UI prototype (Components, Hỏi đáp, Cài đặt) và link artifact tương tác gốc.
- `wiki/pages/lo-trinh-va-lan.md` — tổng quan 8 làn thi công, mốc, đường găng, nguyên tắc chia việc, trạng thái tiến độ hiện tại. **Chi tiết từng hạng mục** (mã, giờ, phụ thuộc, tiêu chí xong chính xác) vẫn tra trực tiếp `docs/lo-trinh.md` — trạng thái `✅`/`🚧` ở đó mới là nguồn thật, wiki chỉ tổng hợp.

`docs/` (`nghiep-vu.md`, `cong-nghe.md`, `lo-trinh.md`) là **nguồn sự thật gốc** (đặc biệt `lo-trinh.md` cho trạng thái thi công) và là nơi `/sora-new-feature` ghi lại tiến độ — sửa ở đó khi quyết định/lộ trình đổi, rồi dùng skill `sora-wiki` để đồng bộ lại wiki, đừng chỉ sửa trong `wiki/pages/`.

## Quy trình thi công một hạng mục

Dùng slash command `/sora-new-feature [mã-hạng-mục]` (đọc `.claude/commands/sora-new-feature.md`): chạy lần lượt spec → plan → task → implement cho một hạng mục trong `docs/lo-trinh.md` (tự chọn hạng mục kế tiếp nếu không truyền mã), rồi cập nhật wiki và đánh dấu `✅`/`🚧` trong `lo-trinh.md`. `/sora-new-features` chạy song song nhiều hạng mục, mỗi hạng mục một git worktree + nhánh riêng.

Các bước con có thể gọi riêng: `/sora-spec`, `/sora-plan`, `/sora-task`, `/sora-implement` — đều nhận **mã hạng mục trong `lo-trinh.md`** (dạng `N-01`, `A-05`...) làm mã PBI, lưu artefact vào `.specify/specs/<mã>/`.

Quy ước đọc `lo-trinh.md` (quan trọng khi tự chọn hạng mục kế tiếp): chỉ các bảng ở mục 3–7 có cột đầu dạng `X-nn` mới là hạng mục; một phụ thuộc coi là thỏa khi hạng mục đó đã `✅` (hoặc `🚧` nếu phụ thuộc ghi kèm `(hđ)` — chỉ cần hợp đồng kiểu dữ liệu/IPC đã chốt, chưa cần xong hẳn).

Sau khi thi công, dùng `sora-wiki` skill (hoặc nói "gắn vào wiki") để biên soạn kiến thức mới vào `wiki/`: đọc nguồn thay đổi trong `docs/` (và copy đè vào `wiki/raw/`), cập nhật page liên quan trong `wiki/pages/`, ghi `wiki/log.md`.

Commit theo `/sora-git-commit` (không thêm `Co-Authored-By` trong message do skill tạo, nhưng dòng attribution ở system reminder của phiên vẫn áp dụng khi commit trực tiếp ngoài skill).

## Kiến trúc dự kiến (`wiki/pages/kien-truc-ky-thuat.md`)

```
app/
├── core/   # Go (Wails backend) — business logic, đọc/convert file, gọi LLM, SQLite
│   ├── internal/   # logic nội bộ, không export qua IPC
│   └── pkg/        # method bind cho frontend (IPC contract) — events, types
└── ui/     # Vue (Wails frontend) — hiển thị, tương tác
    ├── src/components/   # UI control `sora-*` tự build (không dùng UI library)
    ├── src/views/
    ├── src/styles/       # SCSS theo BEM
    └── src/shared/       # events.ts, types.ts — hợp đồng dùng chung với core
```

Nguyên tắc bắt buộc khi code core/ui:

- **Core (Go) và UI (Vue) tách biệt qua IPC**: không hard-code chuỗi tên event — mọi event đi qua hằng số tập trung ở `app/core/pkg/events/events.go` ↔ `app/ui/src/shared/events.ts`.
- **Type/const/enum/struct dùng chung** định nghĩa một chỗ: `app/core/pkg/types/types.go` ↔ `app/ui/src/shared/types.ts` — không định nghĩa lặp ở nơi khác.
- **UI component tự build**, không dùng UI library ngoài; class/SCSS theo BEM với tiền tố `sora-*`.
- **SQLite** là DB cục bộ duy nhất; migration là file `.sql` đánh version trong `app/core/database/migrations/`, áp dụng tuần tự qua migration runner tự viết (không dùng ORM migration tool ngoài).
- Mỗi làn (`N`/`C`/`M`/`S`/`F`/`D`/`A`/`X` trong `lo-trinh.md`) sở hữu file/thư mục riêng để hạn chế xung đột khi làm song song — xem bảng "Điểm hay xung đột khi làm song song" ở `docs/lo-trinh.md` mục 1.

## Build/lint/test (một khi có code)

Theo `wiki/pages/kien-truc-ky-thuat.md`, "xong" nghĩa là các lệnh này đều pass (môi trường cloud chỉ Linux, không GUI thật — xem `wiki/pages/moi-truong-thi-cong.md`):

```bash
golangci-lint run --build-tags gtk3  # Go lint (trong app/core)
go test -tags gtk3 ./...              # Go unit test (trong app/core)
eslint .                                # Vue/TS lint (trong app/ui)
vue-tsc --noEmit                        # Vue/TS type check (trong app/ui)
vitest run                              # Vue/TS unit test (trong app/ui)
```

Build/chạy thử Wails v3 trên Linux (trong `app/core`, cần `/root/go/bin` — nơi cài CLI `wails3` — trong `PATH`; dùng `xvfb-run` vì container không có display thật; cần `-tags gtk3` vì môi trường chỉ có GTK3/WebKit2GTK 4.1, không có GTK4 mặc định của Wails v3 — xem `wiki/pages/wails-v3-migration.md`):

```bash
wails3 build -tags gtk3
xvfb-run -a wails3 dev
```

Build/kiểm thử cho Windows/macOS **không** thực hiện được trong môi trường cloud này — cần máy thật tương ứng (xem hạng mục `X-03` trong `docs/lo-trinh.md`).
