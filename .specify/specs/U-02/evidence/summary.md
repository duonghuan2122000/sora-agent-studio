# Bằng chứng: U-02 — Workflow GitHub Actions build đa nền tảng

## File thêm mới

`.github/workflows/release.yml` — trigger `workflow_dispatch` duy nhất, input `version` tuỳ chọn (fallback đọc `scripts/version.sh`/`VERSION`), 3 job `build-linux`/`build-macos`/`build-windows` trên `ubuntu-latest`/`macos-latest`/`windows-latest`.

## T005 — Validate YAML

```
$ GOBIN=/tmp/gobin go install github.com/rhysd/actionlint/cmd/actionlint@latest
$ /tmp/gobin/actionlint .github/workflows/release.yml
(không có output — exit 0, không lỗi)
```

```
$ python3 -c "import yaml; yaml.safe_load(open('.github/workflows/release.yml'))"
parsed OK
```

**SC-001 đạt**: YAML hợp lệ cú pháp/schema GitHub Actions theo `actionlint` (không cài sẵn trong môi trường, cài tạm qua `go install` để verify) và parse YAML thuần.

## T006 — Đọc lại xác nhận cấu trúc

```
$ python3 -c "
import yaml
d = yaml.safe_load(open('.github/workflows/release.yml'))
print('jobs:', list(d['jobs'].keys()))
print('on:', list(d[True].keys()))
"
jobs: ['build-linux', 'build-macos', 'build-windows']
on: ['workflow_dispatch']
```

- **SC-002 đạt**: đủ 3 job đúng 3 OS, mỗi job có step build (`wails3 build ...`) + `actions/upload-artifact@v4`.
- **SC-003 đạt**: trigger duy nhất `workflow_dispatch`, input `version` tuỳ chọn (`required: false`), mỗi job có bước "Resolve version" fallback `./scripts/version.sh` khi input rỗng.

## Giới hạn đã ghi trong spec (Trường hợp biên)

Không chạy thật workflow trên GitHub Actions trong phiên này (cần trigger `workflow_dispatch` thật qua giao diện/API GitHub với quyền Actions, và cần runner Windows/macOS thật) — đã verify bằng `actionlint` + đọc lại cấu trúc theo đúng tiêu chí xong ghi trong `docs/lo-trinh-v2.md` ("hoặc `act`/dry-run cấu hình YAML hợp lệ qua `actionlint`").
