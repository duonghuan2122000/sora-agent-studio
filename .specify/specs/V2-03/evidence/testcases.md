# Test case — V2-03: FE render bong bóng chat theo blocks

## T003 — `HoiDapView.spec.ts`

- `bugfix: mở lại hội thoại cũ có blocks ... vẫn hiện đúng đoạn text + file chip (V-06/V2-03)`: `GetConversation` trả message có cả `content`/`generatedFile` lẫn `blocks` (như BE thật trả từ V2-02) → bong bóng hiện đúng đoạn text (markdown, không còn cú pháp `##`) + file chip. PASS (cập nhật từ test cũ — hành vi mới hiện cả 2, không chỉ chip)
- `hội thoại cũ chỉ có content (chưa có blocks, trước V2) → vẫn hiển thị đúng text thường, không lỗi (V2-03, FR-004)` (mới): message không có `blocks` (giả lập dữ liệu rất cũ) → fallback `messageBlocks()` ra 1 block text, hiện đúng nội dung, không có chip. PASS
- `BE trả blocks text+file (bất kể câu hỏi diễn đạt thế nào) → hiện nút Tải file .md, tải đúng nội dung của riêng block file, không lẫn đoạn dẫn (V-06/V2-03)` (cập nhật): tải file gọi đúng nội dung của block `file`, không còn phụ thuộc `stripChatPreamble`. PASS
- `BE trả blocks text+file → bong bóng hiện cả đoạn dẫn lẫn file chip, bấm chip mở panel đúng nội dung file, không lẫn đoạn dẫn (V-05/V-06/V2-03)` (cập nhật): panel mở đúng theo `filePanelBlockIndex`, chỉ chứa nội dung block `file`, không lẫn block `text`. PASS
- `BE trả nhiều block file trong cùng 1 câu trả lời → hiện đủ số chip, mỗi chip mở đúng nội dung file của nó (V2-03, SC-001)` (mới): 2 block `file` trong 1 câu trả lời → 2 chip, mở đúng nội dung từng file, không lẫn nhau. PASS
- `BE không báo generatedFile → dù trả lời có cú pháp markdown vẫn render inline, không hiện file chip (V-06)`: không đổi, vẫn PASS (fallback 1 block text khi không có `blocks`/`generatedFile`).
- Toàn bộ 38 test trong file (kể cả markdownFile D-05, crawledPage K-06, không liên quan `blocks`) đều PASS — không có hồi quy.

## T004 — Build & test tổng hợp

```
# npx vue-tsc --noEmit (app/ui) — pass
# npx vitest run (app/ui) — 29 file, 154 test, tất cả PASS
```

Ghi chú: Đã xoá `stripChatPreamble`/`HR_LINE_RE` (dead code — nội dung file giờ là block riêng, không còn cần tách câu dẫn bằng dòng `---`). Không đổi BE (`V2-01`/`V2-02` đã xong) — chỉ đổi cách FE đọc/hiển thị.
