# Kế hoạch triển khai: U-04 — Tích hợp updater chính thức

## File sẽ thêm/sửa

- `app/core/internal/update/update.go` (mới) — `Config(repo, currentVersion string) (updater.Config, error)`: tạo `github.Provider` trỏ `repo`, trả `updater.Config{CurrentVersion, Providers, Window: updater.WindowNone}`.
- `app/core/internal/update/update_test.go` (mới) — unit test dùng `updater.New(fakeHost)` + `Updater.Init(cfg)` với mock `updater.Provider` tự viết (không gọi mạng thật), test 3 trường hợp + lỗi mạng.
- `app/core/main.go` — gọi `app.Updater.Init(cfg)` sau khi tạo `app` (dùng `update.Config("duonghuan2122000/sora-agent-studio", version)`), log warning nếu lỗi (không `log.Fatal`, vì updater không phải điều kiện khởi động bắt buộc).
- `.specify/specs/U-04/evidence/summary.md`.

## Quyết định kỹ thuật chính

1. Dùng provider có sẵn `github.com/wailsapp/wails/v3/pkg/updater/providers/github` (đã verify: `Check()` tự so sánh semver qua `semver.IsNewer`, trả `(nil, nil)` khi không có bản mới hơn — đúng khớp FR-002/FR-003 mà không cần tự viết logic so sánh version).
2. Test dùng mock `updater.Provider` tự viết (struct có `Name()`/`Check()`/`Download()`) thay vì gọi provider GitHub thật — tránh phụ thuộc mạng trong unit test, đúng cách "mock provider" acceptance criteria yêu cầu. 3 case: provider trả `Release{Version: "9.9.9"}` (mới hơn) → `Updater.Check()` trả về release đó; provider trả `nil, nil` (đại diện cũ hơn/bằng — đúng theo hợp đồng `Provider` mà `github.Provider` cũng tuân theo) → `Check()` trả `nil, nil`; provider trả lỗi → `Check()` trả lỗi, không panic.
3. Cần một `fakeHost` tối giản implement `updater.Host` interface (`Emit`, `OnEvent`, `OpenWindow`, `Quit` — no-op) để gọi `updater.New(fakeHost)`.
4. `main.go` không fail cứng khi `update.Config` lỗi (ví dụ sai định dạng repo) — chỉ log, vì đây không phải điều kiện khởi động bắt buộc của app (updater là tính năng phụ).

## Rủi ro / điểm cần chú ý

- Không gọi API GitHub thật trong test — toàn bộ test chạy offline, không cần network trong môi trường cloud.
- Không thêm goroutine polling (`CheckInterval` để 0/unset) theo đúng "Ngoài phạm vi" trong spec.
