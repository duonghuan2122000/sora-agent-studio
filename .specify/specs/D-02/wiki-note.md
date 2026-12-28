# Wiki note: D-02 — Converter Word → Markdown

- Đã làm: thêm `ConvertDocxToMarkdown(blocks []parser.Block) string` trong package `internal/converter`, chuyển output của `ParseDocx` (F-02) sang Markdown.
- File code chính: `app/core/internal/converter/docx.go`, test `app/core/internal/converter/docx_test.go`.
- Quy tắc map: `headingN` → `N` dấu `#`; `paragraph` → nguyên text; `list` → luôn bullet `- ` (shortcut: `Block` không phân biệt numbered/bullet); `table` → Markdown table chuẩn, hàng đầu là header, escape `|` trong cell bằng `\|`; bảng rỗng (0 hàng) bỏ qua, không panic.
- Quyết định mới: đây là converter đầu tiên tạo package `internal/converter` (D-01 Excel converter vẫn chưa làm) — cấu trúc package/file đặt tiền lệ cho D-01, D-03.
- Trang wiki nên cập nhật: `wiki/pages/kien-truc-ky-thuat.md` (bổ sung `internal/converter/` vào cấu trúc `app/core`), `wiki/pages/lo-trinh-va-lan.md` (D-02 chuyển trạng thái).
- Test: `go test ./internal/converter/...` pass (3 test), `gofmt`/`golangci-lint` sạch trên file mới. Log: `.specify/specs/D-02/evidence/test-output.txt`.
