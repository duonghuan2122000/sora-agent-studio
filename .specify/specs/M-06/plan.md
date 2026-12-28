# Kế hoạch triển khai: M-06 — Overlay kéo-thả file phủ khung chat (chế độ gọn)

## File thêm/sửa

- `app/ui/src/composables/useFileDragOverlay.ts` (mới): state `isDragging`, đếm `dragenter`/`dragleave` để tránh nhấp nháy, handler `onDragEnter/onDragOver/onDragLeave/onDrop`, emit callback `onDropFiles(files: File[])`.
- `app/ui/src/components/sora-drag-overlay/sora-drag-overlay.vue` (mới) + `.scss` (mới): overlay hiển thị khi `isDragging`, tái dùng phong cách `sora-dropzone--active` (icon + text), class BEM `sora-drag-overlay`.
- `app/ui/src/views/HoiDapView.vue` (sửa): bọc `.sora-hoi-dap__body` bằng div có các listener từ composable, render `<sora-drag-overlay v-if="isDragging">`, phát event `files-dropped` (emit ra ngoài view hoặc xử lý nội bộ — chọn emit đơn giản qua composable callback, log tạm `console.debug` hoặc gán biến `lastDroppedFiles` để test/compose sau bởi F-06, không gọi API).
- `app/ui/src/composables/useFileDragOverlay.spec.ts` (mới): test giả lập DragEvent.
- `app/ui/src/components/sora-drag-overlay/sora-drag-overlay.spec.ts` (mới).

## Quyết định kỹ thuật chính

- Đếm độ sâu dragenter/dragleave (`dragDepth`) thay vì chỉ bật/tắt bằng dragleave đơn thuần — tránh nhấp nháy khi con trỏ đi qua các phần tử con bên trong vùng chat (đáp ứng FR-002, kịch bản 4).
- Composable thuần (không phụ thuộc Vue component) để test dễ dàng bằng cách gọi trực tiếp handler với `DragEvent` giả lập (`new DragEvent('drop', { dataTransfer })`), không cần mount component đầy đủ cho phần logic đếm.
- Overlay chỉ emit danh sách file thô (`Array.from(event.dataTransfer.files)`), không đọc nội dung — đúng FR-004/ngoài phạm vi.
- Gắn listener ở wrapper bọc `.sora-hoi-dap__body` (chat + insight panel) vì đó là "khung chat" theo M-01 — không gắn ở `document` để tránh ảnh hưởng toàn trang.

## Rủi ro / BR liên quan

- Rủi ro: `dragleave` có thể bắn ra khi con trỏ rời khỏi 1 phần tử con dù vẫn còn trong vùng chat → xử lý bằng đếm độ sâu (đã nêu ở trên).
- BR liên quan: mục 3.2 `docs/nghiep-vu.md` ("Giao diện kéo-thả để nạp tài liệu vào phiên làm việc") — hạng mục này chỉ là phần UI lắng nghe sự kiện, chưa nạp file thật (sẽ nối ở F-06).
