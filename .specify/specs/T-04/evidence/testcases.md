# Test cases: T-04 — Theo dõi trạng thái ẩn/hiện cửa sổ để thông báo

## T002/T003: notifyIfHidden + previewText

| Test | Input | Expected | Actual |
|---|---|---|---|
| `TestSendMessageNotifiesOnlyWhenWindowHidden` — cửa sổ mặc định (chưa ẩn) | `SendMessage(0, ..., 0)` | notifier không được gọi | PASS |
| `TestSendMessageNotifiesOnlyWhenWindowHidden` — sau `SetWindowHidden(true)` | `SendMessage(...)` với reply dài 150 ký tự | notifier gọi đúng 1 lần, đúng `conversationID`, preview cắt còn 120 rune + `"..."` | PASS |
| `TestSendMessageNotifiesOnlyWhenWindowHidden` — sau `SetWindowHidden(false)` | `SendMessage(...)` | không gọi thêm (vẫn đúng 1 lần tổng cộng) | PASS |
| `TestPreviewTextCatNganTheoRune` — chuỗi ngắn | `previewText("ngắn", 120)` | trả nguyên, không cắt | PASS |
| `TestPreviewTextCatNganTheoRune` — chuỗi dài UTF-8 đa byte | `previewText(strings.Repeat("đ", 200), 120)` | cắt đúng 120 rune + `"..."`, không vỡ ký tự | PASS |

## Bug đi kèm đã sửa (không thuộc phạm vi T-04 nhưng chặn build/test `package main`)

`app_test.go` có 7 lời gọi `GetConversation`/`a.GetConversation` thiếu 2 tham số (lệch chữ ký từ `PG-01`). Lỗi tồn tại từ khi `PG-01` merge, chưa ai phát hiện vì `package main` không build/test được trong môi trường cloud trước đây (thiếu `libgtk-3-dev`/`libwebkit2gtk-4.1-dev`/`libsoup-3.0-dev`). Phiên này cài được các gói qua `apt-get` (khác lần thử trước) → `package main` build/test được lần đầu → lộ lỗi → đã sửa (thêm `, 0, 0` đúng chữ ký mới).

## Lệnh đã chạy

```
$ go build -tags gtk3 ./...
BUILD_OK

$ go vet -tags gtk3 ./...
VET_OK

$ go test -tags gtk3 ./...
ok  	sora-agent-studio/core	0.078s
ok  	sora-agent-studio/core/cmd/sign-release	(cached)
?   	sora-agent-studio/core/database/migrations	[no test files]
ok  	sora-agent-studio/core/internal/analysis	(cached)
ok  	sora-agent-studio/core/internal/connections	(cached)
ok  	sora-agent-studio/core/internal/converter	(cached)
ok  	sora-agent-studio/core/internal/crypto	(cached)
ok  	sora-agent-studio/core/internal/database	(cached)
ok  	sora-agent-studio/core/internal/embedding	(cached)
ok  	sora-agent-studio/core/internal/files	(cached)
ok  	sora-agent-studio/core/internal/history	(cached)
ok  	sora-agent-studio/core/internal/llm	(cached)
ok  	sora-agent-studio/core/internal/parser	(cached)
ok  	sora-agent-studio/core/internal/settings	(cached)
ok  	sora-agent-studio/core/internal/tray	(cached)
ok  	sora-agent-studio/core/internal/update	(cached)
ok  	sora-agent-studio/core/internal/webcrawl	(cached)
?   	sora-agent-studio/core/pkg/events	[no test files]
?   	sora-agent-studio/core/pkg/types	[no test files]
```

## Không chụp ảnh

Hạng mục không có UI, không đổi giao diện — thuần logic BE (giống T-01/T-02/T-03).

## T004: nối main.go

`appWindowController.Show()` gọi thêm `coreApp.SetWindowHidden(false)`; `win.OnWindowEvent(WindowClosing, ...)` gọi thêm `coreApp.SetWindowHidden(true)` trong hide callback. Verify bằng đọc code + build pass (phần này không có unit test tự động vì `main()`/`application.New` thật không chạy được trong môi trường cloud — nối dây đơn giản, cùng pattern đã chấp nhận ở T-01/T-02/T-03).
