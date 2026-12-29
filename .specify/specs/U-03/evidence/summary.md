# Bằng chứng: U-03 — Job release

## Sửa `.github/workflows/release.yml`

- Job `build-linux` thêm `outputs: version: ${{ steps.version.outputs.value }}`.
- Thêm job `release` (`needs: [build-linux, build-macos, build-windows]`, `permissions: contents: write`): 3 bước `actions/download-artifact@v4` (linux/macos/windows → `dist/<os>/`), bước `gh release create "v${VERSION}" --title "v${VERSION}" --generate-notes <3 file>` dùng `GITHUB_TOKEN` mặc định.

## T003 — Validate YAML

```
$ /tmp/gobin/actionlint .github/workflows/release.yml
(không có output — exit 0)
```

## T004 — Đọc lại cấu hình

```python
jobs: ['build-linux', 'build-macos', 'build-windows', 'release']
release.needs: ['build-linux', 'build-macos', 'build-windows']
release.permissions: {'contents': 'write'}
release.steps: ['actions/checkout@v4', 'actions/download-artifact@v4', 'actions/download-artifact@v4', 'actions/download-artifact@v4', 'Tạo GitHub Release']
build-linux.outputs: {'version': '${{ steps.version.outputs.value }}'}
```

- **SC-001 đạt**: `actionlint` không báo lỗi.
- **SC-002 đạt**: job `release` có `needs` đủ 3 job build, 3 bước download-artifact + bước tạo release với tag `v${VERSION}` (lấy từ output job `build-linux`).
- **SC-003 đạt**: `gh release create` không truyền `--draft`/`--prerelease` → mặc định published, latest (trừ khi `VERSION` tự chứa hậu tố pre-release trong chuỗi tag, theo đúng giả định FR-005).

## Giới hạn

Không chạy thật trên GitHub Actions trong phiên này (cần trigger `workflow_dispatch` thật + quyền Actions, ngoài khả năng môi trường cloud) — đúng tiêu chí "xong" ghi trong `docs/lo-trinh-v2.md` cho hạng mục nối tiếp `U-02` (cùng cơ chế validate bằng `actionlint`).
