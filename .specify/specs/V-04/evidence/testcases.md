# Test case — V-04: Nút tải file .md cho mọi khối markdown

## T002 — writeMarkdownToPath dùng chung (BE)

- **Test**: `TestWriteMarkdownToPath` (`app/core/app_export_test.go`, đã có sẵn từ D-05)
- **Input**: `writeMarkdownToPath(path, "## tiêu đề\nnội dung")`
- **Expected**: đọc lại file tại `path` khớp đúng nội dung
- **Actual**: khớp
- **Pass/Fail**: PASS (dùng chung cho cả `ExportMarkdownFile` và `ExportMarkdownContent` mới)

## T007a — Câu trả lời AI tự sinh markdown → hiện nút tải, tải đúng nội dung gốc

- **Test**: `câu trả lời AI tự sinh markdown (không qua file) → hiện nút Tải file .md, tải đúng nội dung gốc (V-04)` (`app/ui/src/views/HoiDapView.spec.ts`)
- **Input**: hỏi "tạo giúp tôi 1 bản tóm tắt dạng .md", mock `SendMessage` trả `content: '## Tóm tắt\n\n| A | B |\n|---|---|\n| 1 | 2 |'` (không `markdownFile`/`crawledPage`)
- **Expected**: khối trả lời hiện nút text "Tải file .md"; bấm → gọi `ExportMarkdownContent(content, 'cau-tra-loi.md')` đúng nội dung gốc
- **Actual**: đúng như expected
- **Pass/Fail**: PASS

## T007b — Câu trả lời text thuần không có cú pháp markdown → không hiện nút tải

- **Test**: `câu trả lời AI text thuần không có cú pháp markdown → không hiện nút Tải file .md (V-04)` (`app/ui/src/views/HoiDapView.spec.ts`)
- **Input**: hỏi "hôm nay là thứ mấy?", mock trả `content: 'Hôm nay là thứ Ba.'`
- **Expected**: không có nút text "Tải file .md" trong khối trả lời (nút "Xem chỉ số nổi bật" dùng chung class vẫn có thể hiện, không tính)
- **Actual**: đúng như expected
- **Pass/Fail**: PASS

## T008 — Hồi quy khối markdownFile (D-05/V-02)

- **Test**: `xem nội dung file dạng markdown → render qua sora-markdown-preview, không còn text thô; tải file vẫn gọi ExportMarkdownFile (V-02)` (test có sẵn, không sửa)
- **Expected**: khối `markdownFile` vẫn render + bấm "Tải file .md" vẫn gọi `ExportMarkdownFile(fileID, name)` như cũ
- **Actual**: PASS, không bị ảnh hưởng bởi thay đổi V-04

## T009 — Build & test tổng hợp

```
# go build -tags gtk3 -buildvcs=false ./... (app/core)
(không có output = thành công)

# go test -tags gtk3 ./... (app/core)
ok  	sora-agent-studio/core	0.467s
ok  	sora-agent-studio/core/cmd/sign-release	0.490s
ok  	sora-agent-studio/core/internal/analysis	0.484s
ok  	sora-agent-studio/core/internal/connections	0.290s
ok  	sora-agent-studio/core/internal/converter	0.645s
ok  	sora-agent-studio/core/internal/crypto	0.518s
ok  	sora-agent-studio/core/internal/database	0.953s
ok  	sora-agent-studio/core/internal/embedding	0.209s
ok  	sora-agent-studio/core/internal/files	0.930s
ok  	sora-agent-studio/core/internal/history	0.810s
ok  	sora-agent-studio/core/internal/llm	0.860s
ok  	sora-agent-studio/core/internal/parser	0.920s
ok  	sora-agent-studio/core/internal/settings	0.755s
ok  	sora-agent-studio/core/internal/tray	0.404s
ok  	sora-agent-studio/core/internal/update	0.634s
ok  	sora-agent-studio/core/internal/webcrawl	0.150s

# npx vue-tsc --noEmit (app/ui)
(không có output = thành công)

# npx vitest run (app/ui)
 Test Files  29 passed (29)
      Tests  147 passed (147)
```

## Ghi chú chụp ảnh giao diện

Môi trường thi công là desktop Windows thật (không phải cloud headless), ứng dụng chạy qua
`wails3 dev` mở cửa sổ WebView2 native — không có URL trình duyệt công khai để `agent-browser`/
Browser pane điều khiển hay chụp ảnh trực tiếp. Phần hiển thị nút "Tải file .md" đã được xác
minh bằng test DOM thật (`@vue/test-utils` mount + jsdom) ở T007a/T007b, assert đúng text nút
hiện/ẩn theo nội dung — tương đương kiểm tra trực quan cho thay đổi UI nhỏ (chỉ thêm 1 nút).
Không đính kèm `result.png`.

## Bổ sung sau review: bỏ câu dẫn chat khi tải file

Phát hiện khi test tay: nội dung tải về gồm cả câu dẫn chat của LLM ("Tuyệt vời! Dưới đây là...")
trước phần nội dung thật, ngăn cách bằng dòng gạch ngang markdown (`---`). Thêm
`stripChatPreamble(content)` trong `HoiDapView.vue`, cắt bỏ phần trước dòng gạch ngang đầu tiên
(nếu có) trước khi gọi `ExportMarkdownContent`.

- **Test**: `câu trả lời AI có câu dẫn chat trước dòng gạch ngang → tải file bỏ phần dẫn, chỉ giữ nội dung thật (V-04)`
- **Input**: `content = 'Tuyệt vời! Dưới đây là file markdown.\n\n---\n\n## Tóm tắt\n\nNội dung thật.'`
- **Expected**: `ExportMarkdownContent` được gọi với `'## Tóm tắt\n\nNội dung thật.'` (đã bỏ phần dẫn + dòng `---`)
- **Actual**: đúng như expected
- **Pass/Fail**: PASS (32/32 test `HoiDapView.spec.ts` qua, `vue-tsc --noEmit` qua)
