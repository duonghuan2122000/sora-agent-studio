# Test cases: T-07 — Tuỳ chọn bật/tắt thông báo khi có câu trả lời mới

## T002: BE — `TestSendMessageNotifierTatTuyChon`

| Bước | Input | Expected | Actual |
|---|---|---|---|
| Mặc định chưa cấu hình, cửa sổ ẩn | `SendMessage(...)` | notifier gọi (FR-003: thiếu = bật) | PASS |
| Lưu `notifications_enabled=false`, cửa sổ ẩn | `SendMessage(...)` | notifier không gọi thêm (FR-002) | PASS |
| Lưu `notifications_enabled=true`, cửa sổ ẩn | `SendMessage(...)` | notifier gọi lại | PASS |

## T005: FE

| Test | Input | Expected | Actual |
|---|---|---|---|
| `useNotificationSettings` — mặc định | `GetSetting` trả `''` | `enabled=true` | PASS |
| `useNotificationSettings` — đã lưu tắt | `GetSetting` trả `'false'` | `enabled=false` | PASS |
| `useNotificationSettings.setEnabled` | gọi `false` rồi `true` | `SaveSetting` gọi đúng `('notifications_enabled', 'false'|'true')` | PASS |
| `CaiDatView` — checkbox mặc định bật | mount tab Prompt & Instruction | checkbox checked | PASS |
| `CaiDatView` — tắt checkbox | `.setValue(false)` | `SaveSetting('notifications_enabled', 'false')` gọi | PASS |

Phát hiện khi chạy full suite: `AppShell.spec.ts` mount `CaiDatView` qua route `/cai-dat` nhưng mock bindings thiếu `GetSetting`/`SaveSetting` (dùng bởi `usePromptSettings`/`useNotificationSettings`) → unhandled rejection. Đã thêm 2 mock đó vào `AppShell.spec.ts`.

## Lệnh đã chạy

```
$ go build -tags gtk3 ./... && go vet -tags gtk3 ./...
BUILD_OK / VET_OK

$ go test -tags gtk3 ./...
ok toàn bộ package (gồm core, internal/notify, ...)

$ npx vitest run
Test Files  31 passed (31)
     Tests  168 passed (168)

$ npx vue-tsc --noEmit
TSC_OK

$ npx eslint .
✖ 3 problems (0 errors, 3 warnings)   ← pre-existing (vue/no-v-html), không liên quan T-07
```

## Không chụp ảnh

Thay đổi UI nhỏ (1 checkbox trong tab có sẵn) — xác nhận qua test tích hợp (`CaiDatView.spec.ts`), không cần ảnh chụp.
