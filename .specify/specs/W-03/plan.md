# Kế hoạch triển khai: W-03 — Sinh lại binding FE cho Wails v3

## File sẽ thêm/sửa

- `app/ui/package.json` — thêm dependency `@wailsio/runtime@3.0.0`; `npm install`.
- `app/ui/bindings/` — đã sinh sẵn qua `wails3 task common:generate:bindings` (18 Methods/11 Models/1 Service, khớp `App` thật). Giữ nguyên, commit vào repo (không gitignore — cần cho `vue-tsc`/`vitest` chạy mà không cần build Go trước).
- Composables sửa import: `useChat.ts`, `useConnections.ts`, `useConversationHistory.ts`, `useHighlights.ts`, `usePromptSettings.ts`, `useSessionFiles.ts`.
- Views/components sửa import: `views/HoiDapView.vue`, `components/HelloWorld.vue` (không dùng ở route nào, vẫn sửa cho đồng bộ vì còn import `wailsjs`).
- Test sửa mock: `useChat.spec.ts`, `useSessionFiles.spec.ts`, `useHighlights.spec.ts`, `components/AppShell.spec.ts`, `views/HoiDapView.spec.ts`, `views/HoiDapView.layout.spec.ts`, `views/CaiDatView.spec.ts`.
- Xoá hẳn `app/ui/wailsjs/` sau khi không còn file nào import.

## Quyết định kỹ thuật chính

1. **Đường dẫn import mới**: hàm IPC từ `app/ui/bindings/sora-agent-studio/core/app` (cùng độ sâu `../../` như `wailsjs/go/main/App` cũ, nên không đổi số lượng `../`). Mock test trỏ theo path này.
2. **Event**: `wailsjs/runtime` (`EventsOn(name, cb)`, cb nhận thẳng payload) → `@wailsio/runtime` (`On(name, cb)`, cb nhận `WailsEvent<{name, data, sender}>`). Giữ nguyên hằng số tên event ở `shared/events.ts`; bọc callback để destructure `.data` ngay trong composable (`On(NAME, (ev) => { const payload = ev.data; ... })`), không đổi logic xử lý payload.
3. **Null-safety ở biên IPC**: binding v3 sinh kiểu nghiêm hơn v2 cho mọi slice Go (`[]T` → `T[] | null` vì JSON `null` khi slice rỗng/nil) — ví dụ `ListConnections(): ModelConnection[] | null`, `ModelConnection.availableModels: RemoteModel[] | null`, `ListConversations(): Conversation[] | null`, `ConversationDetail.messages: Message[] | null`, `SelectFiles(): string[] | null`. `shared/types.ts` (hợp đồng dùng chung, không đổi theo CLAUDE.md) vẫn định nghĩa các field này không-null. Thêm lớp chuyển đổi mỏng ngay tại nơi gọi IPC trong composable (ví dụ `result ?? []`), không đổi `shared/types.ts` lẫn logic nghiệp vụ phía sau.
4. **Test mock**: `vi.mock('../../wailsjs/...')` → `vi.mock('../../bindings/sora-agent-studio/core/app', ...)` + `vi.mock('@wailsio/runtime', ...)`; helper `emit()` trong test gọi callback với `{ data: payload }` thay vì `payload` trực tiếp, khớp đúng shape `WailsEvent` thật.
5. Không đổi `shared/events.ts`, không đổi `app/core` (đã xong ở `W-02`).

## Rủi ro / điểm cần chú ý

- `HelloWorld.vue` không được route nào dùng (orphan scaffold cũ) nhưng vẫn import `wailsjs` — phải sửa hoặc xoá để không còn tham chiếu `wailsjs/` (chọn sửa import, giữ file để không đổi phạm vi ngoài ý).
- `useConnections.ts` cần adapter 2 chiều (gửi lên không cần đổi vì field khớp hệt; nhận về cần map `availableModels: null → []`).
- Giữ đúng FR-004: không đổi chữ ký public của composable nào.
