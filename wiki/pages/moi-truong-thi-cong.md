---
title: Môi trường thi công & build/test
date: 2026-12-27
tags: [moi-truong, cloud, linux]
sources: [cong-nghe.md]
---

# Môi trường thi công & build/test

Phân biệt rõ hai nền tảng:

- **Nền tảng người dùng cuối (mục tiêu sản phẩm)**: Windows, macOS, Linux — Wails build native cho cả ba, app chạy offline hoàn toàn trên máy người dùng.
- **Môi trường thi công/test (các phiên Claude Code, container cloud)**: chỉ có **Linux (Ubuntu)**, không có màn hình thật.

## Hệ quả cho cách thi công

Mọi hạng mục trong [[lo-trinh-va-lan]] phải thi công **và** test được bằng công cụ dòng lệnh trên Linux:

- Biên dịch/chạy thử: `wails build` / `wails dev`, dùng `Xvfb`/`xvfb-run` để có display ảo khi cần webview thật khởi động — không yêu cầu nhìn thấy cửa sổ bằng mắt.
- **Lệnh Linux đã kiểm chứng (N-01):** Ubuntu 24.04 chỉ có `webkit2gtk-4.1`, nên build/dev cần `-tags webkit2_41`; `wails dev` cần biến `WAILS_DEV_ALLOWED_HOSTS=wails.localhost` nếu không webview bị từ chối host và log có lỗi. Cài thêm gói apt: `libgtk-3-dev libwebkit2gtk-4.1-dev xvfb xauth`. Chụp màn hình ảo: `import -window root` (ImageMagick) khi `Xvfb` đang chạy.
- **Cài CLI `wails` khi cần build thật (X-03):** container cloud không có sẵn CLI `wails`; cài bằng `go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.4` (khớp version `go.mod`). `wails doctor` có thể báo sai thiếu `libwebkit` dù `libwebkit2gtk-4.1-dev` đã cài — đây là false negative đã xác nhận, bỏ qua cảnh báo và build thẳng. Build thật qua `wails build -tags webkit2_41` còn tự regenerate đúng `app/ui/wailsjs/go/main/App.{d.ts,js}`/`models.ts` khớp API hiện có — ưu tiên dùng thay cho sửa tay các file này khi CLI đã có sẵn.
- Tiêu chí "xong" luôn dựa trên: build không lỗi, `go test ./...`, `vitest run`, lint pass, test tự động — **không** dựa trên thao tác tay trên GUI thật.
- So khớp UI với [[prototype-ui]] (`prototype/*.dc.html`) bằng cách đọc code/snapshot, không mở app bằng mắt thường.

## Giới hạn

- **Build/test cho Windows và macOS không thực hiện được trong môi trường cloud** (thiếu toolchain + máy thật). Các hạng mục liên quan (đóng gói đa nền tảng, kiểm thử UI theo từng OS) chỉ làm được khi có máy thật tương ứng.
- Khi một hạng mục không thể verify đầy đủ trong cloud (cần webview hiển thị thật, cần OS khác Linux), hạng mục đó phải ghi rõ giới hạn trong tiêu chí xong, chỉ đánh `✅` phần verify được bằng CLI; phần còn lại để trạng thái "cần người dùng tự kiểm tra trên máy thật".
- **✅ X-03 đã verify đóng gói Linux**: `wails build -tags webkit2_41` ra binary `app/core/build/bin/sora-agent-studio`; chạy bằng `xvfb-run -a <binary>` rồi gửi `SIGTERM` → thoát sạch (exit 143, không crash/panic/treo). DB SQLite + master key (`S-08`) tạo đúng chỗ: `~/.config/sora-agent-studio/app.db` và `master.key`. Build/test Windows/macOS vẫn **chưa** verify — cần máy thật tương ứng.
