# Kế hoạch triển khai: U-05 — Ký bản phát hành (Ed25519)

## File sẽ thêm/sửa

- `app/core/cmd/sign-release/main.go` (mới) — CLI: `-genkey` in cặp khoá hex mới; `<file>` ký file bằng khoá riêng đọc từ env `UPDATER_PRIVATE_KEY` (hex), ghi `<file>.sig`.
- `app/core/cmd/sign-release/main_test.go` (mới) — test sinh khoá, ký, xác thực pass/fail khi tamper.
- `app/core/internal/update/signed_provider.go` (mới) — `WithSignature(p updater.Provider, repo string) updater.Provider`: bọc `Check()`, tải thêm `<asset>.sig` qua URL public `https://github.com/<repo>/releases/download/<tag>/<asset>.sig`, gán vào `Release.Verification{SignatureAlgo: "ed25519", Signature: ...}`. Hàm tải là `var fetchSigBytes` (package-level, swap được trong test).
- `app/core/internal/update/update.go` (sửa) — `Config(repo, currentVersion, publicKeyHex string) (updater.Config, error)`: giữ nguyên provider GitHub hiện có, bọc thêm `WithSignature`, decode `publicKeyHex` (rỗng → bỏ qua, không bắt buộc chữ ký, theo FR-005) gán `updater.Config.PublicKey`.
- `app/core/internal/update/signed_provider_test.go` (mới, `package update`) — override `fetchSigBytes`, test `Check()` gán đúng Verification; test lỗi mạng khi tải `.sig` không làm crash.
- `app/core/main.go` (sửa) — thêm `var updaterPublicKeyHex = ""` (ldflags-injectable như `version`), truyền vào `update.Config(updaterRepo, version, updaterPublicKeyHex)`.
- `.github/workflows/release.yml` (sửa) — job `release`: thêm `actions/setup-go`, bước "Ký release" chạy `go run ./cmd/sign-release <file>` cho cả 3 binary (dùng secret `UPDATER_PRIVATE_KEY`), đính kèm thêm 3 file `.sig` vào `gh release create`.
- `docs/release.md` (sửa) — thêm ghi chú bước một-lần: tạo khoá qua `go run ./cmd/sign-release -genkey`, lưu private key vào GitHub Secret `UPDATER_PRIVATE_KEY`, public key vào biến build (ldflags) khi phát hành thật.
- `.specify/specs/U-05/evidence/summary.md`.

## Quyết định kỹ thuật chính

1. Khoá hex thô (32 byte public/64 byte private `crypto/ed25519`), không dùng định dạng OpenSSH của `ssh-keygen` — đơn giản hoá nhúng ldflags + ký bằng Go thuần trong CI, không cần `openssl`/chuyển đổi định dạng.
2. Chữ ký trên **digest SHA-256 của file**, không phải raw bytes — đúng cách `ed25519Verifier` nội bộ của `app.Updater` xác thực (đã đọc source `pkg/updater/verify.go`: `ed25519.Verify(pub, digest, signature)` với `digest` là SHA-256 streaming trong lúc tải).
3. `WithSignature` chỉ gán `Signature`/`SignatureAlgo`, không gán `Digest` — vì `Verification.Digest` rỗng thì framework bỏ qua kiểm tra digest riêng (chỉ verify chữ ký trên digest tự tính trong lúc tải, không cần sidecar checksum riêng).
4. `fetchSigBytes` lấy từ URL tải asset public, không qua GitHub API/token — asset của release public tải được trực tiếp qua `releases/download/<tag>/<file>`.
5. `main.go` không fail cứng khi `publicKeyHex` rỗng (dev/build không ldflags) — theo đúng FR-005, giữ pattern đã làm ở `U-04`.

## Rủi ro / điểm cần chú ý

- Không tạo secret `UPDATER_PRIVATE_KEY` thật trên GitHub trong phiên này (cần quyền chủ repo, thao tác thủ công trên GitHub UI) — chỉ cung cấp công cụ + workflow step, test bằng khoá tự sinh trong unit test/CLI.
- Không chạy thật `workflow_dispatch` trên GitHub Actions (như `U-02`/`U-03`) — chỉ validate bằng `actionlint`.
