# Bằng chứng: U-04 — Tích hợp updater chính thức

## File thêm/sửa

- `app/core/internal/update/update.go`: `Config(repo, currentVersion string) (updater.Config, error)` — tạo `github.Provider` trỏ repo, trả `updater.Config{CurrentVersion, Providers, Window: updater.WindowNone}` (headless).
- `app/core/internal/update/update_test.go`: `noopHost`/`noopWindow` (implement `updater.Host`/`updater.WindowHandle` no-op), `fakeProvider` (mock `updater.Provider`), 5 test case.
- `app/core/main.go`: gọi `app.Updater.Init(update.Config(updaterRepo, version))` sau `RegisterService`, chỉ log warning nếu lỗi (không `log.Fatal`).

## T005 — `go test -tags gtk3 ./internal/update/... -v`

```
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

**SC-001/SC-002 đạt**: 3 trường hợp đúng theo FR-002/FR-003 (mock provider trả release mới hơn → `Check()` trả đúng release; trả `nil,nil` — đại diện cũ hơn/bằng theo đúng hợp đồng `updater.Provider` — → `Check()` trả `nil`; trả lỗi mạng → `Check()` trả lỗi, test không panic/timeout).

## `go test -tags gtk3 ./...` (toàn bộ `app/core`)

```
ok  	sora-agent-studio/core	0.126s
ok  	sora-agent-studio/core/internal/analysis	(cached)
ok  	sora-agent-studio/core/internal/connections	0.086s
ok  	sora-agent-studio/core/internal/converter	(cached)
ok  	sora-agent-studio/core/internal/crypto	(cached)
ok  	sora-agent-studio/core/internal/database	(cached)
ok  	sora-agent-studio/core/internal/embedding	0.022s
ok  	sora-agent-studio/core/internal/files	(cached)
ok  	sora-agent-studio/core/internal/history	(cached)
ok  	sora-agent-studio/core/internal/llm	0.010s
ok  	sora-agent-studio/core/internal/parser	(cached)
ok  	sora-agent-studio/core/internal/settings	(cached)
ok  	sora-agent-studio/core/internal/update	0.004s
```

`go vet -tags gtk3 ./...` — không lỗi. **SC-003 đạt**.

## T006 — Chạy thử binary thật

```
$ GOFLAGS="-tags=gtk3" go build -ldflags "-X main.version=$(cat ../../VERSION)" -o /tmp/sora-u04-run .
$ xvfb-run -a timeout --signal=TERM 5 /tmp/sora-u04-run
2026/12/29 04:12:13 sora-agent-studio version 0.1.0
...INF Build Info: Wails=v3.0.0 ...
...INF Quitting application...
exit=0
```

App khởi động bình thường với `app.Updater.Init(update.Config("duonghuan2122000/sora-agent-studio", "0.1.0"))` thật (không gọi mạng — `Init` chỉ lưu cấu hình, `Check()` mới gọi GitHub), không log lỗi updater, không crash, thoát sạch khi SIGTERM.

Đã dọn binary tạm, không commit vào repo.
