# Đặc tả tính năng: Workflow GitHub Actions build đa nền tảng

**Mã PBI**: U-02
**Hạng mục lộ trình**: U-02
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

Dự án cần một quy trình build đa nền tảng (Windows/macOS/Linux) chạy trên GitHub Actions, kích hoạt **thủ công** (`workflow_dispatch`) khi người chủ repo muốn "publish app" — không tự động chạy mỗi lần push/PR. Mỗi lần kích hoạt, build 3 binary tương ứng 3 hệ điều hành, dùng số phiên bản từ `VERSION` (nguồn phiên bản duy nhất, đã có từ `U-01`) trừ khi người dùng ghi đè qua input.

## Kịch bản & luồng người dùng

### Luồng chính
Người chủ repo vào tab Actions trên GitHub, chọn workflow, bấm "Run workflow", tuỳ chọn nhập version (hoặc để trống dùng `VERSION`). Workflow chạy song song 3 job (Windows/macOS/Linux), mỗi job build ra binary cho đúng OS đó và đính kèm làm artifact có thể tải về.

### Kịch bản chấp nhận
1. Workflow chỉ có trigger `workflow_dispatch`, không tự chạy khi push/PR.
2. Input `version` tuỳ chọn; nếu để trống, job đọc giá trị từ file `VERSION` ở root (qua `scripts/version.sh`, đã có từ `U-01`).
3. 3 job build (`windows-latest`, `macos-latest`, `ubuntu-latest`) chạy độc lập trong cùng một lần dispatch, mỗi job tạo artifact binary riêng cho OS đó.
4. File YAML hợp lệ theo `actionlint` (hoặc tương đương) — không có lỗi cú pháp/schema.

### Trường hợp biên
- Môi trường cloud hiện tại (Claude Code session) chỉ chạy được Linux, không có runner Windows/macOS thật và không trigger được `workflow_dispatch` thật trên GitHub (cần quyền Actions + chạy trên GitHub) — tiêu chí "xong" ở hạng mục này chấp nhận verify bằng cách validate cú pháp/schema YAML (qua `actionlint` hoặc tương đương), không bắt buộc chạy thật cả 3 job trong môi trường cloud.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI có file workflow `.github/workflows/release.yml` với trigger duy nhất là `workflow_dispatch`.
- **FR-002**: Workflow PHẢI nhận input tuỳ chọn `version` (string); khi không truyền, job PHẢI tự đọc giá trị từ file `VERSION` ở root.
- **FR-003**: Workflow PHẢI định nghĩa 3 job build độc lập, chạy trên `windows-latest`, `macos-latest`, `ubuntu-latest`, mỗi job tự cài CLI/dependency cần thiết (Go, Node, `wails3`, các gói hệ thống Linux cho webview) rồi build binary cho đúng OS đó.
- **FR-004**: Mỗi job PHẢI upload binary đã build thành artifact của workflow run (dùng `actions/upload-artifact`), đặt tên artifact phân biệt theo OS.
- **FR-005**: Job build Linux PHẢI dùng đúng cờ `-tags gtk3` (theo `wiki/pages/wails-v3-migration.md`, môi trường chỉ có GTK3/WebKit2GTK 4.1) và inject version qua ldflags giống quy ước ở `U-01`.

## Tiêu chí thành công

- **SC-001**: File YAML workflow hợp lệ cú pháp/schema GitHub Actions (xác nhận qua `actionlint` hoặc công cụ tương đương).
- **SC-002**: Đọc lại nội dung workflow xác nhận đủ 3 job build đúng 3 OS, mỗi job có bước build + upload artifact.
- **SC-003**: Trigger là `workflow_dispatch` duy nhất, có input `version` tuỳ chọn với fallback đọc `VERSION`.

## Giả định

- Dự án chưa có GitHub Actions nào khác (`.github/workflows/` chưa tồn tại) — không cần tích hợp/tránh xung đột với workflow sẵn có.
- `wails3` CLI cài trong mỗi job qua `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0` (khớp version Go module đã dùng ở `W-02`), không giả định runner đã có sẵn.
- Không cần ký (code signing)/notarize binary ở hạng mục này — nằm ngoài phạm vi theo mô tả gốc trong `docs/lo-trinh-v2.md`.

## Ngoài phạm vi

- Không tự động publish GitHub Release hay đính kèm artifact vào release (đó là hạng mục khác, ví dụ `U-03` dùng tag release).
- Không chạy thật workflow trên GitHub Actions trong phiên này (cần tài khoản/quyền Actions thật) — chỉ validate cấu hình.
- Không code sign/notarize binary.
