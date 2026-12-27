# Bằng chứng kiểm chứng: N-01 — Khung dự án Wails

Môi trường: Linux (Ubuntu 24.04), Go 1.27.5, Node 22, Wails CLI v2.17.4, webkit2gtk-4.1 (tag `webkit2_41`), Xvfb.

| # | Kiểm tra | Lệnh | Kết quả |
| --- | --- | --- | --- |
| TC1 (FR-004) | Build production Linux | `cd app/core && wails build -clean -tags webkit2_41` | PASS — exit 0, tạo `build/bin/sora-agent-studio`. Log: `build.log` |
| TC2 (FR-005) | Chạy dev trên màn hình ảo, thoát sạch khi SIGINT sau 90 s | `WAILS_DEV_ALLOWED_HOSTS=wails.localhost xvfb-run -a wails dev -tags webkit2_41` | PASS — Vite ready, app build dev, "Caught quit / Development mode exited", 0 dòng ERR/panic. Log: `dev.log` |
| TC3 (SC-003) | Cấu trúc thư mục khớp plan | `find app -maxdepth 3` | PASS — xem `tree.txt` |
| TC4 (SC-002) | Cửa sổ khởi động hiển thị giao diện | chụp root display khi dev đang chạy | PASS — `screenshot.png` hiện cửa sổ Wails (giao diện mẫu `HelloWorld` của template, sẽ thay ở N-07) |
| TC5 (FR-002) | TypeScript strict + type check | `npm run build` (gọi `vue-tsc --noEmit`) trong TC1 | PASS — `strict: true`, vue-tsc không lỗi |

## Ghi chú

- Dev cần `WAILS_DEV_ALLOWED_HOSTS=wails.localhost`: nếu thiếu, webview bị từ chối host `wails.localhost` và log có dòng ERR. Cần đưa vào lệnh dev của N-06 hoặc tài liệu.
- Dev và build cần tag `webkit2_41` vì Ubuntu 24.04 chỉ có webkit2gtk-4.1.
- Vite xuất bản build vào `app/core/frontend/dist` vì `go:embed` không đọc được thư mục cha.
- Không kiểm chứng build Windows/macOS (cần máy thật, xem X-03).
