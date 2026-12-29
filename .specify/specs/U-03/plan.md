# Kế hoạch triển khai: U-03 — Job release

## File sẽ sửa

- `.github/workflows/release.yml` — thêm job `release` (`needs: [build-linux, build-macos, build-windows]`, `runs-on: ubuntu-latest`).
- `.specify/specs/U-03/evidence/summary.md`.

## Quyết định kỹ thuật chính

1. Mỗi job build (`U-02`) cần output version để job `release` dùng lại đúng tag — thêm `outputs: version: ${{ steps.version.outputs.value }}` vào job `build-linux` (đủ dùng, 3 job build cùng input/`VERSION` nên version giống nhau, chỉ cần lấy từ 1 job).
2. Job `release`: `actions/download-artifact@v4` 3 lần (mỗi artifact một thư mục riêng), rồi dùng `gh release create` (CLI có sẵn trên runner GitHub-hosted, dùng `GITHUB_TOKEN` mặc định) với `--generate-notes` (auto release notes từ commit log) + đính kèm cả 3 file.
3. Tag: `v${{ needs.build-linux.outputs.version }}`.
4. Không đặt draft/prerelease — mặc định `gh release create` tạo published, latest.

## Rủi ro / điểm cần chú ý

- `gh release create` yêu cầu quyền `contents: write` cho `GITHUB_TOKEN` — thêm `permissions: contents: write` ở job `release` (mặc định workflow có thể bị giới hạn read-only tuỳ setting repo).
- Không chạy thật được trên GitHub Actions trong phiên này — chỉ validate bằng `actionlint` + đọc lại cấu trúc, như `U-02`.
