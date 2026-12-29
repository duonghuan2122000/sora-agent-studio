# Kế hoạch triển khai: V-04 — Nút tải file .md cho mọi khối markdown

**Mã PBI**: V-04 | Spec: [spec.md](spec.md)

## File sẽ thêm/sửa

- `app/core/app.go`: thêm `ExportMarkdownContent(content, defaultName string) error` — mở
  Save dialog + ghi `content` thẳng ra path (tái dùng `writeMarkdownToPath` đã có), không qua
  `GetOrConvert`/fileID như `ExportMarkdownFile` (D-05).
- `app/core/app_test.go`: unit test `ExportMarkdownContent` (tách phần ghi file khỏi dialog,
  theo đúng pattern test `ExportMarkdownFile` đã có cho `writeMarkdownToPath`).
- `app/ui/bindings/...`: sinh lại qua `wails3 generate bindings` (tự động khi build/dev, không
  sửa tay).
- `app/ui/src/views/HoiDapView.vue`:
  - Thêm hàm `looksLikeMarkdown(content: string): boolean` — regex nhận diện cú pháp markdown
    đáng kể (heading `^#{1,6} `, bảng `|...|` nhiều dòng liên tiếp, danh sách `^[-*] `/`^\d+\. `,
    in đậm `**...**`), áp dụng cho khối text thường (không phải `markdownFile`/`crawledPage`).
  - Thêm hàm `downloadMarkdownContent(content: string)` gọi `ExportMarkdownContent` với tên mặc
    định cố định (vd `cau-tra-loi.md`), khác `downloadMarkdown(file)` đã có (D-05, theo fileID).
  - Trong khối `v-if="m.role === 'assistant'"` (dòng ~234, nhánh plain text, không có
    `markdownFile`/`crawledPage`): thêm nút "Tải file .md" ngay dưới `v-html` khi
    `looksLikeMarkdown(m.content)` **và** khối không phải đang stream dở (không phải
    `sending && i === messages.length - 1`).
  - Không đổi nhánh `markdownFile`/`crawledPage` đã có (giữ nguyên nút tải cũ, đúng FR-003).
- `app/ui/src/views/HoiDapView.spec.ts`: test mới cho nút tải xuất hiện/ẩn theo nội dung + trạng
  thái stream, và không phá test cũ của nhánh `markdownFile`.

## Quyết định kỹ thuật chính

- Không tái dùng `ExportMarkdownFile(fileID)` vì nội dung AI tự sinh không có bản ghi file
  trong DB (không có `fileID`) — thêm overload BE mới nhận thẳng `content`, cùng pattern Save
  dialog + `writeMarkdownToPath` để tối thiểu thay đổi.
- Nhận diện "đủ là markdown" bằng regex đơn giản trên các cú pháp phổ biến nhất (heading/bảng/
  danh sách/in đậm), không dùng parser AST đầy đủ — đủ cho tiêu chí thành công, tránh nút tải
  xuất hiện ở câu trả lời text thuần (FR-005).
- Trạng thái "đã hoàn tất" dùng điều kiện có sẵn `sending && i === messages.length - 1` (cùng
  pattern nút "Xem chỉ số nổi bật" đang dùng), không cần thêm field mới vào `ChatMessage`.

## Điểm rủi ro / ràng buộc liên quan

- `R-08` (markdown chỉ áp dụng `role === 'assistant'`) — giữ nguyên, không đổi điều kiện này.
- `V-02`/`V-03` (nút tải + toggle preview/nguồn của `markdownFile`) không được đụng tới — tiêu
  chí xong yêu cầu hành vi cũ không đổi.
- `ExportMarkdownContent` dùng `application.Dialog.SaveFileWithOptions` — cần GUI thật để test
  tay; phần ghi file (`writeMarkdownToPath`) đã có unit test tách riêng từ trước, tái dùng.
