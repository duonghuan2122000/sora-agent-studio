# Xác nhận FE: lỗi SendMessage (kể cả lỗi crawl) được hiển thị đúng, không phải message mặc định

## `app/ui/src/composables/useChat.ts`

```
29: const NETWORK_ERROR_RE = /hết thời gian chờ|không kết nối được/
32: export function classifyChatError(message: string): 'network' | 'unknown' {
33:   return NETWORK_ERROR_RE.test(message) ? 'network' : 'unknown'
34: }
...
153:    } catch (e) {
154:      const message = e instanceof Error ? e.message : String(e)
155:      error.value = message
156:      errorKind.value = classifyChatError(message)
```

Mọi lỗi ném ra từ lời gọi IPC `SendMessage` (bao gồm lỗi `buildURLContextMessages`/crawl, đã bọc
`fmt.Errorf("lấy nội dung trang %q thất bại: %w", ...)` ở BE) đều đi qua đúng nhánh `catch` này —
không có xử lý riêng/loại trừ nào cho lỗi crawl. `error.value` lưu **nguyên văn message lỗi
thật**, không phải chuỗi mặc định.

## `app/ui/src/views/HoiDapView.vue`

```
344: <sora-chat-error-card
345:   v-if="chatErrorKind"
346:   :kind="chatErrorKind"
347:   :message="chatError ?? undefined"
348:   @retry="retryChat"
349: />
```

`:message="chatError"` — truyền thẳng nội dung lỗi thật vào component, không phải để trống (nếu
để trống/`undefined`, `sora-chat-error-card.vue` mới dùng `defaultMessages[kind]` chung chung).

## Kết luận

Lỗi crawl thật sự (timeout, SSRF-block, HTTP lỗi, ngưỡng `K-08`) đã được hiển thị rõ ràng cho
người dùng từ trước — qua đúng cơ chế lỗi chung `X-02`, không có đường nào khiến nó bị bỏ qua
hay hiển thị generic. **FR-003 đạt mà không cần sửa code.**
