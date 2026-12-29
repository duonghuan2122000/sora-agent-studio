# Test case — V-05: File chip gọn + panel xem markdown bên phải

## T004a — Bong bóng chỉ hiện file chip, bấm chip mở panel đúng nội dung (V-02/V-05)

- **Test**: `xem nội dung file dạng markdown → bong bóng chat chỉ hiện file chip, bấm chip mở panel bên phải render qua sora-markdown-preview; tải file vẫn gọi ExportMarkdownFile (V-02/V-05)`
- **Input**: convert file `bao-cao.xlsx` → `## Tiêu đề\n\n| A | B |\n|---|---|\n| 1 | 2 |`
- **Expected**: không còn `.sora-hoi-dap__markdown-block` trong bong bóng; có file chip; bấm chip → panel bên phải hiện đúng heading/bảng đã render; nút tải vẫn gọi `ExportMarkdownFile(5, 'bao-cao.md')`
- **Actual**: đúng như expected
- **Pass/Fail**: PASS

## T004b/T005 — Toggle độc lập giữa 2 file chip + mutual-exclusive với panel chỉ số (V-03/V-05)

- **Test**: `toggle preview/mã nguồn trên panel bên phải, độc lập giữa 2 file chip (V-03/V-05)`
- **Input**: 2 câu hỏi liên tiếp tạo 2 khối markdownFile khác nhau (cùng file)
- **Expected**: mở chip 1 → toggle mã nguồn; mở chip 2 → mặc định preview (không kế thừa trạng thái chip 1); quay lại chip 1 → vẫn giữ đúng trạng thái mã nguồn đã chọn trước đó
- **Actual**: đúng như expected
- **Pass/Fail**: PASS

- **Test**: `panel file và panel chỉ số nổi bật dùng chung 1 khu vực, mở cái này tự đóng cái kia (V-05)`
- **Expected**: mở panel file → tiêu đề = tên file; mở panel chỉ số (nút toggle) → tiêu đề đổi thành "Chỉ số nổi bật", chỉ 1 `<aside>` tồn tại; mở lại file chip → tiêu đề đổi lại đúng tên file, vẫn chỉ 1 `<aside>`
- **Actual**: đúng như expected
- **Pass/Fail**: PASS

## T006 — Lỗi convert vẫn hiện trực tiếp, không ẩn sau chip (V-05)

- **Test**: `khối markdownFile bị lỗi convert vẫn hiện trực tiếp trong bong bóng, không ẩn sau file chip (V-05)`
- **Input**: `GetOrConvert` reject lỗi "lỗi đọc file"
- **Expected**: bong bóng hiện `.sora-hoi-dap__chat-error` chứa đúng thông báo lỗi; không có file chip nào
- **Actual**: đúng như expected
- **Pass/Fail**: PASS

## Bổ sung sau review: áp dụng chip + panel cho cả câu trả lời AI tự sinh markdown (V-04)

Phát hiện: lộ trình V-05 ghi rõ phạm vi gồm "file `.md` kết quả, dù từ `D-05` hay AI tự sinh — `V-04`", nhưng bản implement đầu chỉ xử lý khối `markdownFile` (D-05), bỏ sót nhánh AI tự sinh markdown không qua file (V-04) — nhánh đó vẫn hiện toàn bộ nội dung trực tiếp trong bong bóng. Đã sửa: nhánh `m.role === 'assistant'` có `looksLikeMarkdown(m.content)` (và không phải `markdownFile`/`crawledPage`) giờ cũng chỉ hiện file chip (`cau-tra-loi.md`) + nút tải, bấm chip mở đúng nội dung (đã `stripChatPreamble`) ở panel bên phải — dùng chung `filePanelTitle()`/`filePanelContent()` với nhánh `markdownFile`.

- **Test**: `render markdown thật cho câu trả lời AI (qua panel bên phải, V-05), giữ text thuần cho câu hỏi user, và sanitize HTML nguy hiểm (R-08)` — cập nhật từ kiểm tra render trực tiếp sang mở panel; PASS
- **Test**: `câu trả lời AI tự sinh markdown → bong bóng chỉ hiện file chip, bấm chip mở panel đúng nội dung đã bỏ câu dẫn (V-05)` — PASS
- `npx vitest run`: 29 file / 151 test PASS; `vue-tsc --noEmit`: pass

## Bổ sung sau review: hiện chip theo ý định câu hỏi, không theo cú pháp trả lời

Phát hiện: hầu hết câu trả lời AI đều có chút cú pháp markdown (in đậm, danh sách...), `looksLikeMarkdown(m.content)` cũ khiến file chip hiện tràn lan dù người dùng không yêu cầu xuất file. Sửa: bỏ `looksLikeMarkdown`, thêm `wantsMarkdownFile(userContent)` (regex `\.md\b|\bmarkdown\b`) + `precedingUserWantsMarkdownFile(i)` kiểm tra đúng câu hỏi ngay trước message `i` — chỉ hiện chip khi người dùng chủ động yêu cầu file `.md`/markdown.

- **Test**: `render markdown thật cho câu trả lời AI, giữ text thuần cho câu hỏi user, và sanitize HTML nguy hiểm (R-08)` — khôi phục về kiểm tra render inline (câu hỏi không yêu cầu file); PASS
- **Test**: `câu hỏi không yêu cầu file .md/markdown → dù trả lời có cú pháp markdown vẫn render inline, không hiện file chip (V-05)` — PASS
- `npx vitest run`: 29 file / 152 test PASS; `vue-tsc --noEmit`: pass

## T007 — Build & test tổng hợp

```
# npx vue-tsc --noEmit (app/ui)
(không có output = thành công)

# npx vitest run (app/ui)
 Test Files  29 passed (29)
      Tests  150 passed (150)
```
