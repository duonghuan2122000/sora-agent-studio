# N-06 — Lint/test tooling (ghi chú batch, chưa sync wiki)

## Đã làm

- **Go (`app/core`)**: thêm `.golangci.yml` (v2 config, `linters.default: standard` + `errcheck`, `staticcheck`, `unused`). Sửa 3 chỗ không check lỗi return (`rows.Close`, `tx.Rollback` x2, `db.Close` trong test) ở `internal/database/migrate.go` và `migrate_test.go` để qua `errcheck`.
- **Vue/TS (`app/ui`)**: cài `eslint@9`, `@eslint/js`, `typescript-eslint`, `eslint-plugin-vue`, `prettier`, `eslint-config-prettier`, `vitest`, `@vue/test-utils`, `jsdom` (devDependencies). Thêm `eslint.config.js` (flat config, bỏ qua `src/vite-env.d.ts` — file template Vite sinh ra dùng `any`/`{}`), `.prettierrc.json`, `vitest.config.ts` (env `jsdom`). Thêm script `lint`/`typecheck`/`test`/`check` vào `app/ui/package.json`. Thêm 1 test smoke `src/shared/types.spec.ts` vì `vitest run` thoát code 1 khi không có test file nào.
- **Gộp lệnh**: thêm `Makefile` ở gốc repo, target `make check` = build frontend (`npm install && npm run build`, cần thiết vì `app/core/main.go` dùng `//go:embed all:frontend/dist`, không có dist thì `go test`/`golangci-lint` lỗi `pattern ... no matching files found`) rồi chạy `npm run check` (eslint + vue-tsc + vitest) và `golangci-lint run && go test ./...` phía Go.

## Quyết định tự chọn

- golangci-lint cài sẵn là v2.14.0 → dùng config schema v2 (`version: "2"`), không dùng cú pháp v1 cũ.
- Không sửa `src/vite-env.d.ts` (file do Vite template sinh, sẽ bị ghi đè) mà ignore nó trong eslint config.
- Thêm 1 unit test tối thiểu cho UI vì N-06 chỉ cần tooling pass, không cần coverage — nhưng `vitest run` cần ít nhất 1 test file để thoát code 0.

## Kết quả kiểm tra (trên code N-01..N-04 hiện có)

```
make check
```
→ cả 4 lệnh bắt buộc (`golangci-lint run`, `go test ./...`, `eslint .` + `vue-tsc --noEmit`, `vitest run`) pass.

## Việc cần làm khi sync wiki chính thức (không làm trong batch này)

- Cập nhật `docs/lo-trinh.md`: đánh dấu N-06 ✅.
- Cập nhật `wiki/pages/kien-truc-ky-thuat.md` phần "yêu cầu lint/test" với config cụ thể ở trên.
- Copy `docs/lo-trinh.md` mới vào `wiki/raw/` nếu dùng skill `sora-wiki`.
