# wiki-note N-03 — Hợp đồng event khung

- Đã làm: tạo hợp đồng event khung `app/core/pkg/events/events.go` (const `EventExample`) và
  `app/ui/src/shared/events.ts` (object `Events.Example`), kèm comment quy ước thêm hằng số mới
  trong chính 2 file này (không tạo README riêng).
- File code chính: `app/core/pkg/events/events.go`, `app/core/pkg/events/events_test.go`,
  `app/ui/src/shared/events.ts`.
- Quyết định/quy tắc mới:
  - Quy ước tên: Go `EventXxxYyy` (PascalCase, tiền tố `Event`) ↔ TS key camelCase trong object
    `Events`; giá trị chuỗi `"domain:action"` phải khớp y hệt giữa 2 file, thêm cùng lúc.
  - Phụ thuộc N-01 (`wails init`) **chưa xong** khi làm N-03 (app/core, app/ui chỉ có .gitkeep,
    không có 🚧 nào trong lo-trinh.md). Tự chọn: tạo **go.mod tối thiểu**
    (`module sora-agent-studio/core`, go 1.21) và **package.json + tsconfig.json tối thiểu**
    (devDeps `typescript`, `vue-tsc`) chỉ đủ để `go build`/`go test`/`vue-tsc --noEmit` chạy qua —
    không làm thay toàn bộ `wails init`. Khi N-01 chạy, cần rà soát hợp nhất go.mod/package.json
    thật của Wails với 2 file tối thiểu này (có thể trùng tên module/scripts, cần merge thủ công).
- Evidence: `.specify/specs/N-03/evidence/build.log` (go build/test + vue-tsc --noEmit đều pass).
- Trang wiki nên cập nhật: `wiki/pages/kien-truc-ky-thuat.md` (hợp đồng event thật đã tồn tại,
  còn rỗng — quy ước thêm hằng số); `wiki/pages/lo-trinh-va-lan.md` (N-03 xong, nhưng N-01 vẫn
  chưa làm — go.mod/package.json ở app/core, app/ui hiện là bản tối thiểu tạm, không phải kết quả
  N-01 thật, N-01 cần hợp nhất lại khi thi công).
