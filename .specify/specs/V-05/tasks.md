# Tasks: V-05 — File chip gọn + panel xem markdown bên phải

- [X] T001 FE: thêm state `filePanelIndex`/`openFilePanel(i)`/`closeFilePanel()` trong `app/ui/src/views/HoiDapView.vue`; sửa `showInsightPanel()`/`toggleInsightPanel()` để `filePanelIndex.value = null` khi mở panel chỉ số (mutual-exclusive)
- [X] T002 FE: sửa nhánh `v-if="m.markdownFile"` — khi không lỗi, thay khối `sora-tabs`+`sora-markdown-preview`+`<pre>` bằng file chip bấm được (`sora-file-chip` + wrapper `@click="openFilePanel(i)"`), giữ nguyên nút "Tải file .md"; nhánh lỗi (`m.markdownFile.error`) giữ nguyên hiện trực tiếp
- [X] T003 FE: sửa `<aside>` — điều kiện `v-if="insightVisible || filePanelIndex !== null"`, thêm nhánh nội dung file (tiêu đề = tên file, nút đóng gọi `closeFilePanel()`, nội dung dùng lại `sora-tabs`/`markdownViewMode(i)`/`sora-markdown-preview`/`<pre>` của message tại `filePanelIndex`)
- [X] T004 FE: test `app/ui/src/views/HoiDapView.spec.ts` — khối markdownFile không lỗi hiện file chip, không hiện nội dung đầy đủ trong bong bóng; bấm chip mở panel đúng nội dung; đóng panel rồi bấm lại chip cũ mở lại đúng nội dung
- [X] T005 FE: test mutual-exclusive — mở panel chỉ số nổi bật trong khi panel file đang mở → panel file đóng, panel chỉ số mở (và ngược lại)
- [X] T006 FE: test hồi quy — khối `markdownFile.error` vẫn hiện trực tiếp trong bong bóng (không ẩn sau chip); nút tải file từ chip vẫn gọi đúng `downloadMarkdown(file)` như cũ
- [X] T007 Build/test: `vue-tsc --noEmit` pass; `vitest run` 29 file/150 test pass (app/ui) — log trong `.specify/specs/V-05/evidence/testcases.md`
