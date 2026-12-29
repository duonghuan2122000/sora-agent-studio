# Kế hoạch triển khai: V2-03 — FE render bong bóng chat theo blocks

**Chế độ**: gọn (FE, 1 làn, 3h)

## File thêm/sửa

- `app/ui/src/composables/useChat.ts`: `ChatMessage` thêm `blocks?: MessageBlock[]` (import từ `shared/types`); `doSend` gán `message.blocks = reply.blocks ?? undefined`; `loadConversation` gán `blocks: m.blocks ?? undefined` (cùng cách coi `null` → `undefined` đã làm cho `generatedFile`).
- `app/ui/src/views/HoiDapView.vue`:
  - Thêm helper `messageBlocks(m): MessageBlock[]` — trả `m.blocks` nếu có phần tử, không thì suy ra `[{type: BLOCK_TYPE_TEXT, content: m.content}]` (tương thích message local-only chưa có blocks: bong bóng đang stream, user message).
  - Đổi `filePanelIndex` thành cặp `(filePanelIndex, filePanelBlockIndex)` — `openFilePanel(i, blockIndex?)`; `filePanelTitle()`/`filePanelContent()` đọc theo `markdownFile` (giữ nguyên) hoặc theo đúng block (`messageBlocks(m)[filePanelBlockIndex]`) thay vì `generatedFile`/`stripChatPreamble`.
  - Template: thay khối `v-if="...generatedFile..."` bằng `v-for` qua `messageBlocks(m)` khi `m.role === 'assistant' && !m.markdownFile && !m.crawledPage` — block `file` render chip + nút tải (gọi `openFilePanel(i, bi)`, `downloadMarkdownContent(b.content, b.filename)`), block khác render markdown như cũ. Nhánh `markdownFile`/`crawledPage` giữ nguyên logic hiện có (không đi qua blocks, là tính năng khác — D-05/K-06).
  - Xoá `stripChatPreamble`/`HR_LINE_RE` (dead code sau khi bỏ hẳn, vì nội dung file giờ là `b.content` riêng, không còn gộp chung 1 chuỗi cần tách bằng dòng `---`); `downloadMarkdownContent` bớt gọi `stripChatPreamble`.
- `app/ui/src/views/HoiDapView.spec.ts`: cập nhật/thêm test theo acceptance scenarios (nhiều block, nhiều file, chỉ text, hội thoại cũ không có `blocks`).

## Quyết định kỹ thuật

- Không đổi `GeneratedFile`/IPC — BE (`V2-02`) đã luôn trả `blocks` ở cả `ChatReply` lẫn `GetConversation` (kể cả hội thoại cũ, qua `ParseMessageContent` fallback) — FE chỉ cần đọc `m.blocks`, không cần tự phân biệt định dạng cũ/mới.
- Giữ nguyên UI chip/panel đã có (`sora-file-chip`, panel bên phải) — chỉ đổi nguồn dữ liệu cấp cho nó (`b.content`/`b.filename` thay `m.content`/`m.generatedFile.name` + `stripChatPreamble`).
- `messageBlocks()` fallback 1 block text cho message local-only (chưa gửi lên BE: user bubble, bong bóng đang stream) — các case này không bao giờ có file nên không ảnh hưởng FR-002/SC-001.

## Rủi ro

- Bong bóng đang stream (`m.blocks` chưa có, `m.content` đang nối dần) phải vẫn render markdown mượt như cũ qua fallback — không đợi `blocks` mới hiện (trường hợp biên trong spec).
- `filePanelBlockIndex` phải reset khi đóng panel hoặc mở panel khác (tránh lẫn index cũ).
