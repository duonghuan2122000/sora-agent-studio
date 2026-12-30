# Test cases: T-06 — FE tự focus đúng hội thoại khi click OS notification

## T003: `useFocusConversation.spec.ts`

| Test | Input | Expected | Actual |
|---|---|---|---|
| nhận `FOCUS_CONVERSATION` đang ở `/cai-dat` | emit `{conversationId: 7}` | `pendingConversationId=7`, `pendingNonce` tăng 1, route chuyển `/hoi-dap` | PASS |
| đã ở `/hoi-dap` | emit `{conversationId: 9}` | route vẫn `/hoi-dap` (không điều hướng thừa) | PASS |

## T004: `AppShell.spec.ts` (tích hợp AppShell + HoiDapView qua router thật)

| Test | Input | Expected | Actual |
|---|---|---|---|
| T-06: nhận `FOCUS_CONVERSATION` từ màn Cài đặt | mount AppShell ở `/cai-dat`, emit `{conversationId: 2}` | route chuyển `/hoi-dap`, `GetConversation` gọi đúng `2` | PASS |

## Lệnh đã chạy

```
$ npx vitest run
Test Files  30 passed (30)
     Tests  164 passed (164)

$ npx vue-tsc --noEmit
TSC_OK

$ npx eslint .
✖ 3 problems (0 errors, 3 warnings)   ← pre-existing (vue/no-v-html), không liên quan T-06
ESLINT_OK
```

Phía BE không đổi ở hạng mục này (chỉ FE tiêu thụ hợp đồng `FOCUS_CONVERSATION` đã có từ `T-05`) — không cần chạy lại `go test`.

## Không chụp ảnh

Thay đổi không hiện UI mới (chỉ logic điều hướng nội bộ) — hành vi quan sát được qua test tích hợp (route + gọi đúng `GetConversation`), không cần ảnh chụp.
