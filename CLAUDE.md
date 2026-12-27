# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Trạng thái hiện tại

Đây là giai đoạn **lập kế hoạch/scaffold**: `app/core`, `app/ui`, `docker`, `scripts`, `wiki` hiện chỉ có `.gitkeep` — chưa có code thật. Nguồn sự thật cho mọi quyết định là 3 file trong `docs/`:

- `docs/nghiep-vu.md` — mục tiêu nghiệp vụ (Hỏi đáp, đọc file PDF/Word/Excel, chuyển đổi sang `.md`, phân tích thông tin), ràng buộc, ngoài phạm vi.
- `docs/cong-nghe.md` — quyết định kỹ thuật: nền tảng Wails (Go + Vue), kiến trúc IPC, UI component tự build, SCSS/BEM, SQLite, quy ước dùng chung, yêu cầu type safety/lint/test. **Mục 0** chốt rõ: app nhắm Windows/macOS/Linux, nhưng các phiên Claude Code (cloud, không màn hình thật) chỉ build/test được trên Linux bằng dòng lệnh (`wails build`, `go test`, `vitest`, `xvfb-run` khi cần webview) — không dựa vào thao tác tay trên GUI hay build thử Windows/macOS.
- `docs/lo-trinh.md` — lộ trình thi công: mọi hạng mục ≤4 giờ (thi công + test), chia theo làn (`N` nền tảng, `C` component library, `M` Hỏi đáp, `S` Cài đặt, `F` đọc file, `D` convert `.md`, `A` phân tích/RAG, `X` hoàn thiện). Trạng thái đánh trực tiếp trong ô "Mã": `N-01` chưa làm, `🚧 N-01` đang làm, `✅ N-01` đã xong.

`prototype/` chứa bản xuất tĩnh (`.dc.html`) của UI prototype thiết kế bằng Claude Artifacts — xem `prototype/README.md` để lấy link artifact tương tác gốc. Đây là nguồn tham khảo UI/UX khi thi công làn `C`/`M`/`S`.

## Quy trình thi công một hạng mục

Dùng slash command `/sora-new-feature [mã-hạng-mục]` (đọc `.claude/commands/sora-new-feature.md`): chạy lần lượt spec → plan → task → implement cho một hạng mục trong `docs/lo-trinh.md` (tự chọn hạng mục kế tiếp nếu không truyền mã), rồi cập nhật wiki và đánh dấu `✅`/`🚧` trong `lo-trinh.md`. `/sora-new-features` chạy song song nhiều hạng mục, mỗi hạng mục một git worktree + nhánh riêng.

Các bước con có thể gọi riêng: `/sora-spec`, `/sora-plan`, `/sora-task`, `/sora-implement` — đều nhận **mã hạng mục trong `lo-trinh.md`** (dạng `N-01`, `A-05`...) làm mã PBI, lưu artefact vào `.specify/specs/<mã>/`.

Quy ước đọc `lo-trinh.md` (quan trọng khi tự chọn hạng mục kế tiếp): chỉ các bảng ở mục 3–7 có cột đầu dạng `X-nn` mới là hạng mục; một phụ thuộc coi là thỏa khi hạng mục đó đã `✅` (hoặc `🚧` nếu phụ thuộc ghi kèm `(hđ)` — chỉ cần hợp đồng kiểu dữ liệu/IPC đã chốt, chưa cần xong hẳn).

Sau khi thi công, dùng `sora-wiki` skill (hoặc nói "gắn vào wiki") để biên soạn kiến thức mới vào `wiki/` — đây là wiki tổng hợp dần (không phải RAG), có `index.md`/`log.md` và schema riêng `wiki/CLAUDE.md`.

Commit theo `/sora-git-commit` (không thêm `Co-Authored-By` trong message do skill tạo, nhưng dòng attribution ở system reminder của phiên vẫn áp dụng khi commit trực tiếp ngoài skill).

## Kiến trúc dự kiến (`docs/cong-nghe.md`)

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

Theo `docs/cong-nghe.md` mục 7, "xong" nghĩa là 4 lệnh này đều pass (trong môi trường cloud chỉ Linux, không GUI thật — xem mục 0):

```bash
golangci-lint run          # Go lint
go test ./...               # Go unit test
eslint .                     # Vue/TS lint
vue-tsc --noEmit             # Vue/TS type check
vitest run                   # Vue/TS unit test
```

Build/chạy thử Wails trên Linux (dùng `xvfb-run` vì container không có display thật):

```bash
wails build
xvfb-run wails dev
```

Build/kiểm thử cho Windows/macOS **không** thực hiện được trong môi trường cloud này — cần máy thật tương ứng (xem hạng mục `X-03` trong `docs/lo-trinh.md`).
