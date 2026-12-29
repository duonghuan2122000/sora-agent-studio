# Publish một phiên bản mới (release)

Hướng dẫn thao tác để publish một bản build mới của app lên GitHub Releases, dùng workflow đã thi công ở các hạng mục `U-01`→`U-03` (xem `docs/lo-trinh-v2.md`).

## Các bước

1. **(Tuỳ chọn) Cập nhật version**: sửa file [`VERSION`](../VERSION) ở root repo, ví dụ đổi `0.1.0` → `0.2.0`, commit vào `master`.
   - Có thể bỏ qua bước này nếu muốn ghi đè version ngay ở bước 3 mà không cần sửa file.
2. **Vào GitHub Actions**: mở tab **Actions** của repo → chọn workflow **"Release build"** (`.github/workflows/release.yml`).
3. **Bấm "Run workflow"**:
   - Để trống input `version` → workflow tự đọc từ file `VERSION` (qua `scripts/version.sh`).
   - Hoặc gõ version vào input đó để ghi đè, không cần sửa file `VERSION`.
4. **Chờ 3 job build chạy xong**: `build-linux`, `build-macos`, `build-windows` chạy song song — mỗi job tự cài Go/Node/CLI `wails3`, build binary, upload làm artifact của workflow run.
5. **Job `release` tự chạy tiếp** ngay sau khi cả 3 job build thành công: tạo một GitHub Release mới với tag `v<version>`, đính kèm 3 binary, release notes tự sinh từ commit log, publish làm "Latest release".

## Lưu ý

- Nếu dispatch 2 lần với cùng version, job `release` sẽ lỗi vì tag đã tồn tại trên GitHub — phải tăng `VERSION` (hoặc đổi input) trước khi chạy lại.
- Nếu một trong 3 job build thất bại, job `release` sẽ không chạy (phụ thuộc `needs` cả 3 job) — không có release nào được tạo.
- Workflow chưa từng chạy thật trên GitHub Actions (chỉ validate cấu hình bằng `actionlint` trong môi trường thi công cloud) — lần chạy đầu tiên trên GitHub nên theo dõi log của cả 4 job để chắc không phát sinh vấn đề khi chạy thật (quyền `GITHUB_TOKEN`, cài dependency trên runner thật...).

## Tham khảo

- Cấu hình workflow: [`.github/workflows/release.yml`](../.github/workflows/release.yml)
- Chi tiết kỹ thuật (cách mỗi job resolve version, build, tạo release): [`wiki/pages/kien-truc-ky-thuat.md`](../wiki/pages/kien-truc-ky-thuat.md) mục "Workflow build đa nền tảng" và "Job `release` tạo GitHub Release"
- Hạng mục lộ trình liên quan: `U-01`, `U-02`, `U-03` trong [`docs/lo-trinh-v2.md`](lo-trinh-v2.md)
