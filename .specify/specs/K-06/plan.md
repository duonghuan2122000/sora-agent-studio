# Kế hoạch triển khai: K-06 — Hiện khối nội dung đã crawl trong Hỏi đáp

## File sẽ thêm/sửa

- `app/core/pkg/types/types.go`: thêm `CrawledPage{URL, Title, Content string}`, thêm field `CrawledPage *CrawledPage \`json:"crawledPage,omitempty"\`` vào `ChatReply`.
- `app/ui/src/shared/types.ts`: mirror `CrawledPage` + field `crawledPage?: CrawledPage` trong `ChatReply`.
- `app/core/app.go`: `buildURLContextMessages` trả thêm `*types.CrawledPage` (url, title, content = title+"\n\n"+md hoặc md nếu không có title); `SendMessage` gán vào `reply.CrawledPage`.
- `app/core/app_test.go`: cập nhật/thêm assert `reply.CrawledPage` trong test K-05 đã có cho trường hợp crawl thành công.
- `app/ui/src/composables/useChat.ts`: `ChatMessage` thêm `crawledPage?: { url: string; title: string; content: string }`; khi splice `reply.message` vào `messages`, gắn kèm `crawledPage: reply.crawledPage`.
- `app/ui/src/views/HoiDapView.vue`: thêm nhánh `v-else-if="m.crawledPage"` (sau nhánh `markdownFile`) hiện tiêu đề "Nội dung đã lấy từ `<url>`" + tái dùng `sora-tabs`/`markdownViewMode(i)`/`sora-markdown-preview` y hệt khối markdownFile.
- `app/ui/src/views/HoiDapView.spec.ts`: thêm test mock `SendMessage` trả về `crawledPage`, assert khối hiện đúng + toggle hoạt động.

## Quyết định kỹ thuật chính

1. Mở rộng tối thiểu hợp đồng `ChatReply` (field `omitempty`) thay vì tạo API riêng để FE lấy nội dung crawl — tránh gọi IPC thêm lần, tái dùng đúng response đã có của `SendMessage`.
2. Tái dùng nguyên trạng `markdownViewModes`/`markdownViewMode(i)` (state theo index, từ `V-03`) cho cả khối `crawledPage` — một message không bao giờ có đồng thời cả `markdownFile` và `crawledPage`, nên dùng chung state theo index an toàn, không cần thêm biến mới.
3. Không thêm nút tải `.md` cho khối crawl (khác khối file) — ngoài phạm vi theo spec.

## Rủi ro / điểm cần chú ý

- Field mới trong `ChatReply` là `omitempty`/optional ở cả 2 phía — không phá vỡ test cũ không set giá trị này.
