# Tasks N-03

- [x] T001 Tạo `app/core/go.mod` tối thiểu (module `sora-agent-studio/core`, go 1.21)
- [x] T002 [P] Tạo `app/core/pkg/events/events.go`: 1 hằng số ví dụ + comment quy ước thêm hằng số mới
- [x] T003 [P] Tạo `app/ui/package.json` + `app/ui/tsconfig.json` tối thiểu cho `vue-tsc --noEmit`
- [x] T004 [P] Tạo `app/ui/src/shared/events.ts`: object hằng số tương ứng + comment quy ước
- [x] T005 Test: `app/core/pkg/events/events_test.go` kiểm tra giá trị hằng số
- [x] T006 Chạy `go build ./...` trong `app/core` và `vue-tsc --noEmit` trong `app/ui`, ghi log tóm tắt vào `.specify/specs/N-03/evidence/build.log`
