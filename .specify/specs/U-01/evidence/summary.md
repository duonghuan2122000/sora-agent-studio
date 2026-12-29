# Bằng chứng: U-01 — Nguồn phiên bản duy nhất (VERSION)

## File thêm mới

- `VERSION` (root): `0.1.0`.
- `scripts/version.sh` (executable): đọc và in `VERSION`.

```
$ ./scripts/version.sh
0.1.0
```

## `app/core/main.go`

Thêm `var version = "dev"`, xử lý cờ `--version`/`-version` in version rồi thoát trước khi tạo `application.New`; log version khi khởi động bình thường.

## Build + verify (T004–T006)

```
$ cd app/core && GOFLAGS="-tags=gtk3" go build -ldflags "-X main.version=$(cat ../../VERSION)" -o /tmp/sora-u01-test .
$ /tmp/sora-u01-test --version
0.1.0
```

**SC-001 đạt**: build bằng `VERSION` qua ldflags → `--version` in đúng `0.1.0`.

```
$ go build -ldflags "-X main.version=9.9.9-test" -o /tmp/sora-u01-test2 .
$ /tmp/sora-u01-test2 --version
9.9.9-test
```

**SC-002 đạt**: đổi version qua ldflags (tương đương đổi `VERSION`), build lại, không sửa file Go nào — binary phản ánh đúng số mới.

## Chạy không cờ (FR-004, không crash)

```
$ xvfb-run -a timeout --signal=TERM 5 /tmp/sora-u01-run
2026/12/29 03:54:16 sora-agent-studio version 0.1.0
...INF Build Info: Wails=v3.0.0 ...
...INF Quitting application...
exit=0
```

Log khởi động in đúng `sora-agent-studio version 0.1.0`, app chạy bình thường (AssetFileServerFS phục vụ UI), thoát sạch khi nhận `SIGTERM` (không crash/panic).

## `go build ./...` + `go vet -tags gtk3 ./...`

Cả hai pass, không lỗi — thay đổi không phá vỡ build hiện có.

Đã dọn binary tạm (`/tmp/sora-u01-test*`), không commit vào repo.
