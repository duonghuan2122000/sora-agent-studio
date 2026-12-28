# Plan: D-02 — Converter Word → Markdown

- File thêm mới: `app/core/internal/converter/docx.go`, `app/core/internal/converter/docx_test.go`.
- Hàm `ConvertDocxToMarkdown(blocks []parser.Block) string`, import `sora-agent-studio/core/internal/parser` để dùng type `Block`.
- Quyết định kỹ thuật:
  - headingN → `strings.Repeat("#", n) + " " + Text`.
  - paragraph → Text nguyên dòng.
  - list → luôn dùng `- Text` (shortcut: Block không phân biệt numbered/bullet, nâng cấp khi parser bổ sung field).
  - table → dòng đầu TableRows là header, chèn dòng `| --- | --- |`, các hàng sau nối `|`; escape ký tự `|` trong cell bằng `\|`.
  - Nối các block bằng `\n\n`, trim newline thừa cuối.
- Rủi ro: bảng rỗng (0 hàng) → trả chuỗi rỗng cho block đó, không panic.
- Test: dùng unit test thuần Go (không cần file .docx thật) — dựng `[]parser.Block` tay, so khớp output string, tương tự cách D-01 so khớp output với kỳ vọng.
