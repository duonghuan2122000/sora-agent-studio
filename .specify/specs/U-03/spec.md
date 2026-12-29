# Đặc tả tính năng: Job release — GitHub Release đính kèm artifact

**Mã PBI**: U-03
**Hạng mục lộ trình**: U-03
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

`U-02` đã có workflow `workflow_dispatch` build binary cho 3 OS. Cần thêm một job chạy **sau khi cả 3 job build xong**, tạo một GitHub Release với tag `vX.Y.Z` (lấy từ `VERSION`), đính kèm 3 artifact đã build, publish làm "Latest release", với release notes tự sinh từ commit log.

## Kịch bản & luồng người dùng

### Luồng chính
Sau khi người chủ repo dispatch workflow và cả 3 job build (Linux/macOS/Windows) chạy xong thành công, một job `release` tự động chạy tiếp, tải lại 3 artifact vừa build, tạo một GitHub Release mới với tag đúng version, đính kèm cả 3 file, đặt làm bản release mới nhất.

### Kịch bản chấp nhận
1. Job `release` chỉ chạy sau khi cả 3 job build (`build-linux`, `build-macos`, `build-windows`) thành công — nếu một job build fail, không tạo release.
2. Release được tạo với tag `v<version>` (ví dụ `v0.1.0`), trùng khớp version đã build.
3. Release đính kèm đủ 3 file artifact (`sora-agent-studio-linux`, `sora-agent-studio-macos`, `sora-agent-studio-windows`).
4. Release notes sinh tự động từ commit log kể từ tag trước đó (dùng tính năng auto-generate release notes có sẵn của GitHub), không cần `CHANGELOG.md` riêng (dự án hiện chưa có file này).
5. Release không đánh dấu `draft`/`prerelease` — ở trạng thái published, trở thành "Latest release".

### Trường hợp biên
- Môi trường cloud không trigger/chạy thật workflow trên GitHub Actions được (giống `U-02`) — tiêu chí "xong" chấp nhận validate cấu hình YAML (qua `actionlint`) thay vì chạy thật.
- Nếu tag `v<version>` đã tồn tại (chạy dispatch 2 lần cùng version) — hành vi mặc định của action tạo release là lỗi nếu tag trùng; chấp nhận để lỗi tự nhiên xảy ra (không cần xử lý đặc biệt ở hạng mục Giờ=2 này), người vận hành phải tăng `VERSION` trước khi publish lại.

## Yêu cầu chức năng

- **FR-001**: Workflow PHẢI có job `release` phụ thuộc (`needs:`) vào cả 3 job build, chỉ chạy khi cả 3 đều thành công.
- **FR-002**: Job `release` PHẢI tải lại cả 3 artifact đã build ở các job trước (`actions/download-artifact`).
- **FR-003**: Job `release` PHẢI tạo tag/release theo định dạng `v<version>` (version lấy từ cùng input/`VERSION` đã dùng ở các job build), đính kèm cả 3 file artifact.
- **FR-004**: Release notes PHẢI tự sinh từ commit log (dùng cờ auto-generate của GitHub Release), không yêu cầu `CHANGELOG.md`.
- **FR-005**: Release tạo ra PHẢI ở trạng thái published (không phải draft), và PHẢI là bản mới nhất (không đánh `prerelease` trừ khi version có hậu tố pre-release chuẩn semver, như `-rc.1`).

## Tiêu chí thành công

- **SC-001**: File YAML workflow (đã mở rộng) hợp lệ cú pháp/schema (qua `actionlint`).
- **SC-002**: Đọc lại cấu hình xác nhận job `release` có `needs` đủ 3 job build, có bước download-artifact + tạo release với tag đúng định dạng.
- **SC-003**: Cấu hình release không đặt `draft: true`; không đặt `prerelease: true` trừ khi version chứa hậu tố pre-release.

## Giả định

- Dùng action có sẵn cộng đồng hoặc `gh release create` qua `GITHUB_TOKEN` mặc định của workflow (đủ quyền tạo release trong cùng repo, không cần secret thêm).
- Không cần `CHANGELOG.md` — dùng tính năng tự sinh release notes từ commit history của GitHub.

## Ngoài phạm vi

- Không tự tạo/parse `CHANGELOG.md` (nếu sau này có file này, release notes vẫn ưu tiên auto-generate trừ khi hạng mục khác yêu cầu khác).
- Không xử lý trùng tag một cách đặc biệt (xoá/ghi đè release cũ) — để lỗi tự nhiên nếu dispatch trùng version.
- Không chạy thật trên GitHub Actions trong phiên này.
