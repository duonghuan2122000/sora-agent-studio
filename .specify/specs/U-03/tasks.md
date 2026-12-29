# Danh sách task: U-03

- [x] T001 Sửa `.github/workflows/release.yml`: thêm `outputs: version` vào job `build-linux` (từ step `version`)
- [x] T002 Thêm job `release` (`needs: [build-linux, build-macos, build-windows]`, `permissions: contents: write`): download 3 artifact, `gh release create v<version> --generate-notes` đính kèm cả 3 file
- [x] T003 Validate YAML bằng `actionlint`
- [x] T004 Đọc lại cấu hình xác nhận `needs` đủ 3 job, có download-artifact + tạo release đúng tag, không draft/prerelease (SC-001/SC-002/SC-003)
- [x] T005 Ghi bằng chứng vào `.specify/specs/U-03/evidence/summary.md`
