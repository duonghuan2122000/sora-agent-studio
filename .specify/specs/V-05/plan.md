# Kế hoạch triển khai: V-05 — File chip gọn + panel xem markdown bên phải

**Mã PBI**: V-05 | Spec: [spec.md](spec.md)

## File sẽ thêm/sửa

- `app/ui/src/views/HoiDapView.vue`:
  - Thêm `const filePanelIndex = ref<number | null>(null)` — index trong `messages` của khối
    `markdownFile` đang mở ở panel bên phải (`null` = không mở panel file).
  - Thêm `openFilePanel(i)`: `hideInsight()` rồi `filePanelIndex.value = i`.
  - Thêm `closeFilePanel()`: `filePanelIndex.value = null`.
  - Sửa `showInsightPanel()`/`toggleInsightPanel()`: gọi thêm `filePanelIndex.value = null` trước
    khi mở panel chỉ số (đảm bảo mutual-exclusive, FR-004).
  - Trong nhánh `template v-if="m.markdownFile"` (dòng ~269): bỏ `sora-tabs`/`sora-markdown-preview`/
    `<pre>` hiện trực tiếp; **chỉ khi không lỗi** (FR-005, lỗi vẫn hiện `sora-hoi-dap__chat-error`
    như cũ) thay bằng 1 chip bấm được: bọc `<sora-file-chip>` (name = tên file gốc, `ext` suy từ
    đuôi file, `removable="false"`) trong 1 phần tử bấm được (`role="button"`/`<button>` không
    style sẵn, class mới `sora-hoi-dap__file-chip-trigger`) gọi `openFilePanel(i)`; giữ nguyên nút
    "Tải file .md" ngay cạnh chip (không đổi `downloadMarkdown`).
  - `<aside v-if="insightVisible || filePanelIndex !== null" class="sora-hoi-dap__insight">`: thêm
    nhánh nội dung mới khi `filePanelIndex !== null` — tiêu đề đổi thành tên file
    (`messages[filePanelIndex].markdownFile.name`), nút đóng gọi `closeFilePanel()` thay vì
    `hideInsight()`, nội dung là `sora-tabs` + `sora-markdown-preview`/`<pre>` y hệt những gì đã
    gỡ khỏi bong bóng chat ở trên (tái dùng `markdownViewMode(i)`/`markdownViewModes` đã có, không
    đổi state đó).
  - Nhánh "Chỉ số nổi bật" hiện có giữ nguyên hoàn toàn (chỉ đổi điều kiện `v-if` ở `<aside>` cha
    và nút đóng dùng `closeFilePanel`/`hideInsight` tương ứng theo panel nào đang mở).
- `app/ui/src/views/HoiDapView.spec.ts`: test mới cho file chip (ẩn nội dung đầy đủ trong bong
  bóng, bấm chip mở panel đúng nội dung, đóng rồi mở lại), test mutual-exclusive với insight
  panel, test hồi quy lỗi convert vẫn hiện trực tiếp, test tải file từ chip không đổi.

## Quyết định kỹ thuật chính

- Không tạo composable/store mới cho panel — 1 `ref<number | null>` cục bộ trong
  `HoiDapView.vue` là đủ (file chip chỉ tồn tại trong view này), theo đúng quy ước composable
  nhẹ đã dùng cho `useInsightPanel` (không dùng Pinia).
- Dùng `messages[filePanelIndex]` làm nguồn nội dung panel (không copy riêng state) — tự động
  đồng bộ nếu nội dung message đổi, và giải phóng khi message bị gỡ (dù hiện tại chưa có luồng
  xoá message).
- Tái dùng nguyên `markdownViewMode(i)`/`markdownViewModes` (toggle preview/mã nguồn, V-03) cho
  cả vị trí cũ (không còn) và vị trí mới trong panel — không cần thêm field mới vào `ChatMessage`.
- `crawledPage` (K-06) và lỗi convert giữ nguyên hiện trực tiếp trong bong bóng — ngoài phạm vi
  spec, tránh rủi ro đổi luồng không được yêu cầu.

## Điểm rủi ro / ràng buộc liên quan

- `V-04` (nút tải cho nội dung AI tự sinh, không có `markdownFile`) **không đổi** — chip chỉ áp
  dụng cho nhánh có `m.markdownFile`; nhánh text thường (AI tự sinh, không qua file) vẫn hiện nút
  tải trực tiếp trong bong bóng như V-04, không đưa vào panel (ngoài phạm vi V-05 theo đúng mô tả
  hạng mục, chỉ nhắc tới khối "file `.md` kết quả").
- `C-06` (`sora-chat-bubble`) không đổi — chỉ đổi nội dung bên trong slot.
- Panel dùng chung 1 khung `<aside>` — cần test kỹ mutual-exclusive (FR-004) để không có lúc cả
  2 nội dung cùng hiện hoặc không nội dung nào hiện dù `v-if` true.
