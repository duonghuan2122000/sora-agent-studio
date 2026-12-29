# Danh sách task: U-05

- [x] T001 Tạo `app/core/cmd/sign-release/main.go`: `-genkey` sinh cặp khoá hex; `<file>` ký bằng `UPDATER_PRIVATE_KEY` env, ghi `<file>.sig` (ký digest SHA-256 của file)
- [x] T002 Tạo `app/core/cmd/sign-release/main_test.go`: test sinh khoá hợp lệ, ký+xác thực pass, tamper digest → fail
- [x] T003 Tạo `app/core/internal/update/signed_provider.go`: `WithSignature(provider, repo)` bọc `Check()`, gán `Verification{SignatureAlgo, Signature}` từ `fetchSigBytes` (swappable)
- [x] T004 Tạo `app/core/internal/update/signed_provider_test.go`: override `fetchSigBytes`, test gán đúng Verification + lỗi mạng không crash
- [x] T005 Sửa `app/core/internal/update/update.go`: `Config` nhận thêm `publicKeyHex`, bọc `WithSignature`, set `updater.Config.PublicKey`
- [x] T006 Sửa `app/core/main.go`: thêm `var updaterPublicKeyHex`, truyền vào `update.Config`
- [x] T007 Sửa `.github/workflows/release.yml` job `release`: thêm `setup-go`, bước ký 3 binary, đính kèm `.sig` vào `gh release create`
- [x] T008 Sửa `docs/release.md`: ghi chú bước một-lần tạo khoá + lưu secret
- [x] T009 Chạy `go build ./...` + `go test -tags gtk3 ./...` trong `app/core`
- [x] T010 Validate YAML bằng `actionlint`
- [x] T011 Chạy thử CLI `sign-release` thật (genkey → ký file mẫu → verify bằng `ed25519.Verify`) làm bằng chứng tích hợp
- [x] T012 Ghi bằng chứng vào `.specify/specs/U-05/evidence/summary.md`
