# Bằng chứng: W-03 — Sinh lại binding FE cho Wails v3

## Kết quả

| Kiểm tra | Lệnh | Kết quả |
|---|---|---|
| Type check | `vue-tsc --noEmit` (trong `app/ui`) | PASS — exit 0, không lỗi |
| Test | `vitest run` (trong `app/ui`) | PASS — 127/127 test, 26/26 file test |
| Lint | `eslint .` (trong `app/ui`) | PASS — 0 lỗi, 1 warning pre-existing (`vue/no-v-html` ở `HoiDapView.vue`, đã sanitize qua DOMPurium từ trước, không liên quan thay đổi này) |

## Chi tiết thực hiện

- Sinh binding v3 thật qua `wails3 task common:generate:bindings` (chạy ở `app/core`, output `-d ../ui/bindings`): 1 Service, 18 Methods, 11 Models — khớp đúng `App` thật, không thiếu/thừa method so với `app/ui/wailsjs/go/main/App.d.ts` cũ.
- Thêm dependency `@wailsio/runtime@3.0.0` (đúng version khớp Wails v3.0.0 đã dùng ở `W-02`).
- Đổi toàn bộ import IPC trong 6 composable + `HoiDapView.vue` + `HelloWorld.vue` sang `app/ui/bindings/sora-agent-studio/core/app`.
- Đổi event: `wailsjs/runtime` (`EventsOn`, callback nhận thẳng payload) → `@wailsio/runtime` (`Events.On`, callback nhận `WailsEvent<{data, name, sender}>`) — bọc `ev.data` ngay trong composable, không đổi logic xử lý.
- Chuẩn hoá null-safety ở biên IPC cho các slice Go kiểu `T[] | null` (binding v3 gõ kiểu chặt hơn v2): `ListConnections`, `ListConversations`, `ListRemoteModels`, `SelectFiles`, `GetConversation.messages`, `ModelConnection.availableModels` — thêm `?? []` tại đúng điểm gọi, không đổi `shared/types.ts` (hợp đồng dùng chung) lẫn logic nghiệp vụ composable.
- Cập nhật 7 file test (`vi.mock` path + wrap `Events.On`; `emit()` helper gọi callback với `{ name, data }` khớp đúng shape `WailsEvent` thật).
- Phát hiện 1 lỗi **pre-existing trên `master`** (xác nhận bằng `git stash` rồi chạy lại trên code chưa đổi): `HoiDapView.spec.ts` test "hiện panel Chỉ số nổi bật..." mock `SendMessage` trả về `Message` trần thay vì `{ message, contextUsage }` đúng hợp đồng `ChatReply` — sửa đúng 1 dòng mock (không đổi assertion nghiệp vụ, đúng phạm vi FR-005) để đạt 100% test pass.
- Xoá hẳn `app/ui/wailsjs/` (6 file), không còn tham chiếu nào trong `app/ui/src` hay cấu hình (`eslint.config.js` cập nhật ignore `bindings/**` thay cho `wailsjs/**`).

## Xác nhận 18 method bind không thiếu/đổi tên

So khớp `app/ui/bindings/sora-agent-studio/core/app.ts` với 18 method cũ ở `app/ui/wailsjs/go/main/App.d.ts` (trước khi xoá): `Greet`, `ListConnections`, `SaveConnection`, `DeleteConnection`, `SetDefaultConnection`, `TestConnection`, `ListRemoteModels`, `ListConversations`, `GetConversation`, `SaveMessage`, `SendMessage`, `GetSetting`, `SaveSetting`, `UploadFile`, `SelectFiles`, `GetOrConvert`, `AnalyzeHighlights`, `ExportMarkdownFile` — đủ 18/18, tên và tham số không đổi.
