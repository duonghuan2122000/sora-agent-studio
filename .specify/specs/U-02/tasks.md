# Danh sách task: U-02

- [x] T001 Tạo `.github/workflows/release.yml` với `workflow_dispatch` + input `version` tuỳ chọn
- [x] T002 Thêm job `build-linux` (`ubuntu-latest`): cài Go/Node/apt gtk3+webkit deps, `go install wails3`, resolve version (input hoặc `scripts/version.sh`), `wails3 build -tags gtk3 -ldflags "-X main.version=${VERSION}"`, upload artifact `sora-agent-studio-linux`
- [x] T003 Thêm job `build-macos` (`macos-latest`): cài Go/Node, `go install wails3`, resolve version, `wails3 build -ldflags "-X main.version=${VERSION}"`, upload artifact `sora-agent-studio-macos`
- [x] T004 Thêm job `build-windows` (`windows-latest`): cài Go/Node, `go install wails3`, resolve version (step `shell: bash`), `wails3 build -ldflags "-X main.version=${VERSION}"`, upload artifact `sora-agent-studio-windows`
- [x] T005 Validate YAML: chạy `actionlint` nếu có, nếu không dùng `python3 -c "import yaml; yaml.safe_load(open('.github/workflows/release.yml'))"` xác nhận parse được
- [x] T006 Đọc lại file xác nhận đủ 3 job, mỗi job có bước build + upload-artifact, trigger chỉ `workflow_dispatch` (SC-001/SC-002/SC-003)
- [x] T007 Ghi bằng chứng vào `.specify/specs/U-02/evidence/summary.md`
