# Bằng chứng: U-05 — Ký bản phát hành (Ed25519)

## File thêm/sửa

- `app/core/cmd/sign-release/main.go` — CLI: `-genkey` sinh cặp khoá Ed25519 hex; `<file>` ký digest SHA-256 của file bằng `UPDATER_PRIVATE_KEY` (env), ghi `<file>.sig`.
- `app/core/internal/update/signed_provider.go` — `WithSignature(provider, repo)` bọc `Check()` của provider GitHub, tải `<asset>.sig` từ release public và gán vào `Release.Verification{SignatureAlgo: "ed25519", Signature}`.
- `app/core/internal/update/update.go` — `Config(repo, currentVersion, publicKeyHex)`: decode `publicKeyHex`, set `updater.Config.PublicKey`, dùng `WithSignature(...)` làm provider.
- `app/core/main.go` — thêm `var updaterPublicKeyHex` (ldflags-injectable), truyền vào `update.Config`.
- `.github/workflows/release.yml` — 3 job build nhúng `UPDATER_PUBLIC_KEY` qua ldflags; job `release` thêm bước ký 3 binary bằng `go run ./cmd/sign-release` (secret `UPDATER_PRIVATE_KEY`), đính kèm 3 file `.sig` vào `gh release create`.
- `docs/release.md` — thêm mục "Bước một-lần: tạo khoá ký release".

## T001/T002 — `go test -tags gtk3 ./cmd/sign-release/... -v`

```
=== RUN   TestKyVaXacThuc
--- PASS: TestKyVaXacThuc (0.00s)
=== RUN   TestXacThucThatBaiKhiBiSua
--- PASS: TestXacThucThatBaiKhiBiSua (0.00s)
=== RUN   TestSignFileTaoFileSig
--- PASS: TestSignFileTaoFileSig (0.00s)
PASS
ok  	sora-agent-studio/core/cmd/sign-release	0.004s
```

**SC-001 đạt**: chữ ký hợp lệ trên digest → `ed25519.Verify` pass; digest bị đổi (giả lập asset bị sửa) → `ed25519.Verify` fail.

## T003/T004 — `go test -tags gtk3 ./internal/update/... -v`

```
=== RUN   TestWithSignature_GanDungVerification
--- PASS: TestWithSignature_GanDungVerification (0.00s)
=== RUN   TestWithSignature_KhongCoReleaseMoi
--- PASS: TestWithSignature_KhongCoReleaseMoi (0.00s)
=== RUN   TestWithSignature_LoiMangKhiTaiChuKy_KhongCrash
--- PASS: TestWithSignature_LoiMangKhiTaiChuKy_KhongCrash (0.00s)
=== RUN   TestCheck_ReleaseMoiHon
--- PASS: TestCheck_ReleaseMoiHon (0.00s)
=== RUN   TestCheck_CuHonHoacBang
--- PASS: TestCheck_CuHonHoacBang (0.00s)
=== RUN   TestConfig_TraVeCauHinhHopLe
--- PASS: TestConfig_TraVeCauHinhHopLe (0.00s)
=== RUN   TestConfig_RepoSaiDinhDang
--- PASS: TestConfig_RepoSaiDinhDang (0.00s)
=== RUN   TestCheck_LoiMang_KhongCrash
--- PASS: TestCheck_LoiMang_KhongCrash (0.00s)
PASS
ok  	sora-agent-studio/core/internal/update	0.004s
```

Mock provider + `fetchSigBytes` swap (không gọi mạng thật) xác nhận `WithSignature` gán đúng Verification khi có release mới, bỏ qua khi không có release mới, và lỗi mạng khi tải `.sig` không crash (trả lỗi rõ ràng).

## T009 — toàn bộ `app/core`

```
go build ./...     → không lỗi
go vet -tags gtk3 ./... → không lỗi
go test -tags gtk3 ./... → tất cả package ok (13 package có test, 3 "no test files")
```

**SC-003 đạt**.

## T010 — `actionlint .github/workflows/release.yml`

```
exit=0
```

**SC-002 đạt**: workflow YAML hợp lệ, có bước ký trong job `release`.

## T011 — chạy thử CLI thật

```
$ go run ./cmd/sign-release -genkey
PUBLIC_KEY_HEX=b6543ccf7e41edec3d7928776646e25b541c3420a667482dd3a7f284d3ba93be
PRIVATE_KEY_HEX=f8b082f1...b6543ccf...

$ UPDATER_PRIVATE_KEY=<priv> go run ./cmd/sign-release /tmp/.../bin
đã ký: /tmp/.../bin.sig

$ ls -la /tmp/.../
-rw-r--r-- bin       13 byte
-rw-r--r-- bin.sig   64 byte   ← đúng kích thước chữ ký Ed25519 (ed25519.SignatureSize = 64)
```

Xác nhận công cụ sinh khoá + ký hoạt động thật, không chỉ unit test cô lập.

## FR → kết quả

- FR-001 (CLI sinh khoá): T011 xác nhận.
- FR-002 (CI ký asset, đính kèm `.sig`): workflow đã sửa, validate qua actionlint; chưa chạy thật trên GitHub Actions (cần secret `UPDATER_PRIVATE_KEY` do chủ repo tự tạo — xem `docs/release.md`).
- FR-003 (updater cấu hình khoá công khai + tự tải `.sig`): `update.Config`/`WithSignature`, test T003/T004.
- FR-004 (verify pass/fail): T001/T002 (crypto), và cơ chế `runVerification` nội bộ của `app.Updater` (đã đọc source, không viết lại logic verify — framework tự làm khi `PublicKey` được cấu hình).
- FR-005 (không crash khi thiếu public key): `publicKeyHex` rỗng → `PublicKey` rỗng, `Config()` vẫn trả thành công (test `TestConfig_TraVeCauHinhHopLe` dùng chuỗi rỗng).
