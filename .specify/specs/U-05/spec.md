# Đặc tả tính năng: Ký bản phát hành (Ed25519)

**Mã PBI**: U-05
**Hạng mục lộ trình**: U-05
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

`U-04` đã cấu hình `app.Updater` kiểm tra bản mới từ GitHub Releases nhưng chưa xác thực tính toàn vẹn của file tải về. Cần ký mỗi binary phát hành bằng khoá riêng Ed25519 khi CI publish release (`U-03`), nhúng khoá công khai vào binary lúc build (`W-02`), để updater (`U-04`) xác thực chữ ký trước khi coi bản tải về là hợp lệ — chặn được trường hợp asset bị thay đổi (tấn công/hỏng dữ liệu) trên đường truyền.

## Kịch bản & luồng người dùng

### Luồng chính
Khi CI publish release, mỗi binary được ký bằng khoá riêng (lưu bí mật trong GitHub Secrets), tạo ra một file chữ ký đi kèm. Khi app kiểm tra/tải bản cập nhật, nó dùng khoá công khai đã nhúng sẵn để xác thực chữ ký của file tải về: khớp thì coi là hợp lệ, không khớp (asset bị sửa) thì từ chối, không coi đó là bản phát hành hợp lệ.

### Kịch bản chấp nhận
1. Asset có chữ ký hợp lệ (ký đúng bằng khoá riêng tương ứng khoá công khai đã nhúng) → xác thực **pass**.
2. Asset bị sửa nội dung sau khi ký (giả lập tấn công/hỏng dữ liệu) → xác thực **fail**, app không coi là bản phát hành hợp lệ.
3. Quy trình publish release (`U-02`/`U-03`) PHẢI sinh thêm file chữ ký đi kèm mỗi binary.

### Trường hợp biên
- Chưa có khoá thật trong GitHub Secrets của repo ở phiên này (tạo secret là thao tác thủ công trên GitHub, cần quyền chủ repo) — hạng mục này cung cấp công cụ sinh khoá + bước ký trong workflow, tiêu chí "xong" chấp nhận test logic ký/xác thực bằng khoá tự sinh trong unit test, workflow YAML hợp lệ qua `actionlint`; người chủ repo tự tạo khoá thật và lưu secret trước khi chạy publish release thật.
- Nếu thiếu khoá riêng khi publish (secret chưa cấu hình) → bước ký trong CI phải báo lỗi rõ ràng, dừng job, không âm thầm bỏ qua ký.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI có công cụ dòng lệnh sinh một cặp khoá Ed25519 mới.
- **FR-002**: Quy trình publish release (CI, `U-02`/`U-03`) PHẢI ký từng binary bằng khoá riêng (đọc từ secret CI), tạo file chữ ký đi kèm, đính kèm vào GitHub Release cùng binary.
- **FR-003**: `app.Updater` (`U-04`) PHẢI được cấu hình khoá công khai (nhúng lúc build qua ldflags, giống quy ước `VERSION` ở `U-01`) và tự tải file chữ ký đi kèm khi kiểm tra bản mới.
- **FR-004**: Khi chữ ký hợp lệ, updater PHẢI coi asset là xác thực; khi không hợp lệ (asset bị sửa, chữ ký sai, thiếu chữ ký trong khi đã cấu hình khoá công khai), updater PHẢI từ chối, không coi là bản phát hành hợp lệ.
- **FR-005**: Khi build không nhúng khoá công khai (ví dụ môi trường dev), updater vẫn PHẢI chạy được (không crash) — chỉ không bắt buộc chữ ký.

## Tiêu chí thành công

- **SC-001**: Unit test với khoá Ed25519 tự sinh trong test: ký một digest hợp lệ → xác thực pass; sửa digest sau khi ký (giả lập asset bị sửa) → xác thực fail.
- **SC-002**: Workflow YAML (`.github/workflows/release.yml`, mở rộng) hợp lệ qua `actionlint`, có bước ký mỗi binary trong job `release`.
- **SC-003**: `go build ./...` + `go test -tags gtk3 ./...` (trong `app/core`) qua, không lỗi.

## Giả định

- Thuật toán ký là Ed25519 (đúng tên hạng mục và được `app.Updater` hỗ trợ sẵn).
- Khoá công khai/riêng tư lưu dạng hex (32 byte public / 64 byte private, chuẩn `crypto/ed25519`) thay vì định dạng OpenSSH của `ssh-keygen` — đơn giản hoá việc nhúng vào ldflags và ký trong CI bằng Go thuần, không cần chuyển đổi định dạng khoá.
- Chữ ký áp dụng trên digest SHA-256 của file (không phải toàn bộ nội dung file) — đúng cách `app.Updater` xác thực chữ ký Ed25519 nội bộ.
- Tạo secret `UPDATER_PRIVATE_KEY` trên GitHub và chạy publish release thật là thao tác thủ công ngoài phạm vi phiên này (cần quyền chủ repo) — tài liệu hoá bước này, không thực hiện trong phiên.

## Ngoài phạm vi

- Không tự động xoay vòng (rotate) khoá.
- Không hỗ trợ nhiều thuật toán ký khác ngoài Ed25519 ở hạng mục này.
- Không thực hiện publish release thật với khoá thật trong phiên này.
