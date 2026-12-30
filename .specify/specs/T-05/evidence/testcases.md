# Test cases: T-05 — Gửi OS notification khi có câu trả lời mới

## T005: `internal/notify`

| Test | Input | Expected | Actual |
|---|---|---|---|
| `TestOnClick_GoiDungThuTuKhoiPhucRoiEmitFocus` | `Send(42, ...)` rồi `OnClick(ctrl, emitFocus)()` | `ctrl.Show()` gọi, `emitFocus` gọi đúng 1 lần với `conversationID=42` | PASS |
| `TestOnClick_GoiTheoThuTuDungNgayCaKhiShowCham` | `OnClick(ctrl, emitFocus)()` | `emitFocus` thấy `ctrl.showCalled == true` (Show gọi trước emitFocus) | PASS |

`Send(42, "tiêu đề", "nội dung")` trong test không có notification server/D-Bus session thật trong môi trường cloud này → lỗi (nếu có) chỉ `t.Logf`, không fail test — đúng tinh thần best-effort (FR-002). Chạy thực tế (`go test -v`) log không báo lỗi gửi (môi trường có session D-Bus cơ bản sẵn, `beeep` fallback qua `notify-send`/kdialog nếu cần — không chặn test).

## Lệnh đã chạy

```
$ npm run build (app/ui, để package main embed được frontend/dist)
✓ built

$ go build -tags gtk3 ./...
BUILD_OK

$ go vet -tags gtk3 ./...
VET_OK

$ go test -tags gtk3 ./...
ok  	sora-agent-studio/core	0.649s
...
ok  	sora-agent-studio/core/internal/notify	0.003s
...
(toàn bộ package ok)

$ npx vue-tsc --noEmit (app/ui)
TSC_OK
```

## Giới hạn — không đánh ✅ ngầm phần không verify được

Theo `plan.md` mục "Giới hạn": `beeep.Notify` không có API click callback cross-platform. Hạng mục này implement đúng phần lõi testable:

- ✅ **FR-001/FR-002 (gửi notification, best-effort)**: thật, hoạt động trên cả 3 nền tảng theo tài liệu `beeep` — verify bằng build/test pass + đọc code (`notify.Send` gọi thẳng `beeep.Notify`).
- ✅ **Logic xử lý click (`OnClick`)**: đúng, có unit test (khớp tiêu chí xong "giả lập click → đúng thứ tự gọi").
- ⚠️ **Nối `OnClick` với một click thật trên OS notification thật**: **CHƯA làm** trong hạng mục này — cần API riêng từng nền tảng (D-Bus action trên Linux, Toast Activation COM trên Windows, `NSUserNotificationCenter` delegate trên macOS) và cần desktop thật để verify hành vi (một số desktop environment không kích hoạt action khi click thân thông báo). Không có desktop thật trong môi trường cloud. Để lại khi có máy thật (cùng loại giới hạn đã chấp nhận ở `X-03`).
- `events.FocusConversation`/`FOCUS_CONVERSATION` đã chốt hợp đồng (`T-06` dùng được qua `(hđ)`), nhưng **chưa có nơi nào phát event này thật** trong hạng mục này (vì chưa có click thật để trigger).

## Không chụp ảnh

Hạng mục không có UI, không đổi giao diện — thuần logic BE.
