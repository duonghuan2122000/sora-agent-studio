# Bằng chứng test — R-06

## `go test ./internal/connections/...`
```
ok  	sora-agent-studio/core/internal/connections	0.210s
```
(Toàn bộ `go test ./...` ở package gốc `sora-agent-studio/core` fail từ trước do thiếu
`frontend/dist` cho `//go:embed` — không liên quan R-06, xác nhận lỗi tồn tại trước khi sửa.)

## `npx vitest run src/views/CaiDatView.spec.ts`
```
 Test Files  1 passed (1)
      Tests  8 passed (8)
```
Bao gồm test case mới: "R-06: sửa kết nối đã lưu hiển thị lại bảng model đã tải mà không cần
gọi ListRemoteModels".

## `npx vitest run` (toàn bộ `app/ui`)
```
Test Files  1 failed | 24 passed (25)
     Tests  1 failed | 103 passed (104)
```
1 test fail duy nhất ở `src/views/HoiDapView.spec.ts` ("hiện panel Chỉ số nổi bật khi bấm link
trong câu trả lời") — không liên quan tới file R-06 đã sửa, lỗi tồn tại từ trước (không đụng
tới `HoiDapView.vue`/`.spec.ts` trong hạng mục này).

## `npx eslint .` (app/ui)
Pass, không có lỗi.

## `golangci-lint run ./...` (app/core)
```
main.go:11:12: pattern all:frontend/dist: no matching files found
```
Lỗi duy nhất là thiếu `frontend/dist` (chưa build FE để embed) — tồn tại từ trước, không liên
quan tới thay đổi R-06 (không sửa `main.go`).
