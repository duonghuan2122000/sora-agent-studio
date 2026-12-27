# Plan N-03

File thêm/sửa:
- `app/core/go.mod` (tối thiểu, module `sora-agent-studio/core`, go 1.21)
- `app/core/pkg/events/events.go` (1 hằng số ví dụ + comment quy ước)
- `app/ui/package.json`, `app/ui/tsconfig.json` (tối thiểu, chỉ đủ `vue-tsc --noEmit`)
- `app/ui/src/shared/events.ts` (object hằng số tương ứng + comment quy ước)
- `app/core/pkg/events/events_test.go` (test tồn tại hằng số, build pass)

Quyết định kỹ thuật:
- Không dùng Wails binding thật ở bước này (N-01 làm sau), chỉ đúng 2 file hợp đồng + scaffold module tối thiểu để build/typecheck qua.
- Giữ giá trị chuỗi event giống nhau giữa Go và TS (convention: `domain:action`).

Rủi ro/BR liên quan: phụ thuộc N-01 chưa xong — xem spec.md mục "Quyết định tự chọn". Khi N-01 chạy `wails init`, go.mod/package.json tối thiểu này cần được rà soát hợp nhất (ghi trong wiki-note.md).
