# Đặc tả tính năng: Sinh lại binding FE cho Wails v3

**Mã PBI**: W-03
**Hạng mục lộ trình**: W-03
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

`W-02` đã migrate backend (`app/core`) sang Wails v3, nhưng frontend (`app/ui`) vẫn gọi IPC qua binding v2 cũ (`app/ui/wailsjs/go/main/App.*`, `app/ui/wailsjs/runtime/*`). Cần sinh binding v3 thật (`wails3 generate bindings`), thay toàn bộ import cũ bằng import mới, và chuyển các lệnh gọi event runtime sang gói `@wailsio/runtime`, giữ nguyên hành vi nghiệp vụ hiện có (không đổi logic composable).

## Kịch bản & luồng người dùng

### Luồng chính
Người dùng thao tác bình thường trên app (chat, quản lý kết nối model, upload file, xuất markdown, xem lịch sử hội thoại...) — không có thay đổi gì nhìn thấy được; chỉ lớp gọi IPC phía dưới đổi từ binding v2 sang v3.

### Kịch bản chấp nhận
1. App build/chạy, mọi màn hình (Hỏi đáp, Cài đặt) gọi IPC qua binding v3 mới, không còn import nào trỏ tới `wailsjs/`.
2. Các composable test hiện có (`useChat`, `useConnections`, `useHighlights`, `useSessionFiles`) chạy qua `vitest run` vẫn pass mà không sửa logic nghiệp vụ trong test.
3. Các sự kiện real-time (stream chat, tiến trình parse file) vẫn phát/nhận đúng qua `@wailsio/runtime` với cùng tên hằng số sự kiện đã định nghĩa ở `app/ui/src/shared/events.ts`.

### Trường hợp biên
- Binding v3 đặt tên method/model khác cấu trúc namespace cũ (`main.App` → theo tên service) — cần cập nhật đúng đường dẫn import, không được đổi tên hàm composable gọi ra ngoài.
- Một số hàm test mock trực tiếp `window.go`/`window.runtime` (cách v2 expose) — cần đổi mock sang cách v3 expose (qua `window['wails']` hoặc theo cơ chế of `@wailsio/runtime`) mà không đổi assert nghiệp vụ của test.

## Yêu cầu chức năng

- **FR-001**: Toàn bộ lời gọi IPC trong `app/ui/src/composables/*` và `app/ui/src/views/*` PHẢI dùng binding sinh bởi `wails3 generate bindings` (thư mục `app/ui/bindings/`), không còn tham chiếu `app/ui/wailsjs/`.
- **FR-002**: Mọi lời gọi event runtime (nghe/phát) PHẢI dùng gói `@wailsio/runtime` thay cho `wailsjs/runtime`, giữ nguyên tên hằng số sự kiện ở `app/ui/src/shared/events.ts`.
- **FR-003**: Thư mục `app/ui/wailsjs/` cũ PHẢI được xoá sau khi không còn nơi nào import tới.
- **FR-004**: Không được đổi logic nghiệp vụ hoặc chữ ký public của bất kỳ composable nào (`useChat`, `useConnections`, `useConversationHistory`, `useHighlights`, `usePromptSettings`, `useSessionFiles`) — chỉ đổi cách gọi IPC bên trong.
- **FR-005**: Các file test hiện có (`*.spec.ts`) PHẢI tiếp tục pass; chỉ được sửa phần mock/import IPC trong test cho khớp API mới, không sửa assertion nghiệp vụ.

## Tiêu chí thành công

- **SC-001**: `vue-tsc --noEmit` chạy trong `app/ui` không báo lỗi type liên quan IPC.
- **SC-002**: `vitest run` trong `app/ui` pass 100% số test hiện có.
- **SC-003**: Toàn bộ 18 method bind của `App` (Greet, ListConnections, SaveConnection, DeleteConnection, SetDefaultConnection, TestConnection, ListRemoteModels, ListConversations, GetConversation, SaveMessage, SendMessage, GetSetting, SaveSetting, UploadFile, SelectFiles, GetOrConvert, AnalyzeHighlights, ExportMarkdownFile) có ít nhất một nơi gọi qua binding mới (hoặc được xác nhận chưa dùng ở FE nếu đúng vậy), không method nào còn trỏ về `wailsjs/`.
- **SC-004**: Repo không còn file nào dưới `app/ui/wailsjs/`.

## Giả định

- Service Go duy nhất vẫn tên `App` (theo `W-02`), nên binding v3 sinh ra namespace tương ứng một service, không phải nhiều service nhỏ.
- Không cần thay đổi `eslint`/`lint` rule cho cách import mới — áp dụng theo pattern import tương đối sẵn có trong dự án.
- `wails3 generate bindings` tạo cả file TypeScript model (`-ts -i`) tương đương `wailsjs/go/models.ts` cũ.

## Ngoài phạm vi

- Không đổi giao diện/UX của bất kỳ view nào.
- Không nối thêm method bind mới hay đổi hợp đồng IPC (đó là việc của các hạng mục nghiệp vụ khác).
- Không cập nhật tài liệu `CLAUDE.md`/`cong-nghe.md` (thuộc `W-04`).
