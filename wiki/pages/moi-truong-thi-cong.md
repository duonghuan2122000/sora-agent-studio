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

## Cập nhật (`T-04`, 2026-12-30): `package main` (`app/core`, chứa `app.go`/`app_test.go`) nay build/test được

Trước đây một số phiên ghi nhận `apt-get install libgtk-3-dev libwebkit2gtk-4.1-dev libsoup-3.0-dev` thất bại ("no installation candidate") trong container cloud, khiến `go build`/`go test`/`go vet` trên **toàn bộ `package main`** (không chỉ phần CGO thật) không chạy được — `go list ./...`/`go vet`/`go test ./...` cần parse được cả package `main` dù chỉ muốn test package khác. Ở phiên `T-04`, `apt-get update && apt-get install -y libgtk-3-dev libwebkit2gtk-4.1-dev libsoup-3.0-dev` **chạy thành công** — không rõ lý do khác biệt (có thể do base image/cache apt khác giữa các phiên), nhưng khi cài được, `go build -tags gtk3 ./...`/`go vet -tags gtk3 ./...`/`go test -tags gtk3 ./...` chạy sạch cho **mọi package kể cả `main`**, không cần loại trừ `grep -v '^sora-agent-studio/core$'` như trước nữa — vẫn cần `npm run build` trong `app/ui` trước (do `//go:embed all:frontend/dist` trong `main.go`), và vẫn cần `rm -rf app/core/frontend/dist` (+ `bindings/` nếu có) trước khi commit để không dính artifact build.

**Hệ quả quan trọng đã xảy ra**: vì `package main` chưa từng build/test được trong môi trường cloud suốt từ `PG-01`, một lỗi biên dịch thật trong `app_test.go` (7 lời gọi `GetConversation` thiếu tham số sau khi `PG-01` đổi chữ ký) đã tồn tại không bị phát hiện qua nhiều lần merge — chỉ lộ ra và được sửa khi `T-04` lần đầu chạy `go vet -tags gtk3 .` thành công. Bài học: **khi gói GTK3 cài được**, luôn chạy `go vet -tags gtk3 ./...`/`go test -tags gtk3 ./...` (không loại trừ `main`) như một bước kiểm tra, không giả định môi trường vẫn như lần trước.

## Giới hạn

- **Build/test cho Windows và macOS không thực hiện được trong môi trường cloud** (thiếu toolchain + máy thật). Các hạng mục liên quan (đóng gói đa nền tảng, kiểm thử UI theo từng OS) chỉ làm được khi có máy thật tương ứng.
- Khi một hạng mục không thể verify đầy đủ trong cloud (cần webview hiển thị thật, cần OS khác Linux), hạng mục đó phải ghi rõ giới hạn trong tiêu chí xong, chỉ đánh `✅` phần verify được bằng CLI; phần còn lại để trạng thái "cần người dùng tự kiểm tra trên máy thật".
- **✅ X-03 đã verify đóng gói Linux**: `wails build -tags webkit2_41` ra binary `app/core/build/bin/sora-agent-studio`; chạy bằng `xvfb-run -a <binary>` rồi gửi `SIGTERM` → thoát sạch (exit 143, không crash/panic/treo). DB SQLite + master key (`S-08`) tạo đúng chỗ: `~/.config/sora-agent-studio/app.db` và `master.key`. Build/test Windows/macOS vẫn **chưa** verify — cần máy thật tương ứng.
- **✅ R-14 đã verify tương tác GUI thật qua Xvfb** (không chỉ chụp ảnh tĩnh): cài thêm `xdotool`, `wmctrl`, `fluxbox` (window manager tối giản, cần cho một số dialog GTK hoạt động đúng dưới Xvfb) bằng apt; chạy app dưới `Xvfb` + `fluxbox`, dùng `xdotool`/`wmctrl` để bấm nút/gõ phím thật (ví dụ mở dialog chọn file native `runtime.OpenMultipleFilesDialog`, bấm Cancel/Escape, quan sát app có đóng theo không). Hữu ích cho các hạng mục cần xác nhận hành vi dialog/cửa sổ thật, không chỉ đọc code hay chụp ảnh trạng thái tĩnh — tuy vẫn có giới hạn: một số hành vi (ví dụ bug R-14 gốc) có thể không tái hiện được trong tổ hợp Xvfb+fluxbox dù tái hiện được trên desktop thật, do khác biệt window-manager/portal/bản WebKitGTK.
