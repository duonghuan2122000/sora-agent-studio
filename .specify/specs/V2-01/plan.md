# Kế hoạch triển khai: V2-01 — Type MessageBlock + parse/serialize content

**Chế độ**: gọn (BE, 1 làn, 2h)

## File thêm/sửa

- `app/core/internal/history/content.go` (mới): type `MessageBlock{Type string; Content string; FileName string}` (`Type` là `"text"` hoặc `"file"`, hằng số `BlockTypeText`/`BlockTypeFile`); `ParseMessageContent(raw string) []MessageBlock`; `SerializeMessageContent(blocks []MessageBlock) string`.
- `app/core/internal/history/content_test.go` (mới): test các trường hợp của spec (JSON block mới, plain text cũ, text có marker cũ, rỗng, dữ liệu hỏng, roundtrip serialize→parse).

## Quyết định kỹ thuật

- `ParseMessageContent` thử theo thứ tự, dừng ở match đầu tiên:
  1. `json.Unmarshal` thành `[]MessageBlock` — nếu parse được VÀ không rỗng → coi là định dạng mới.
  2. Regex marker cũ `(?s)\n*<!--sora-file:([^\n>]+)-->\s*$` (y hệt `fileMarkerRe` ở `app.go`, nhưng khai báo riêng trong package này — `internal/history` không import được `package main`, nên chấp nhận trùng lặp nhỏ 1 regex thay vì tái cấu trúc app.go ngoài phạm vi V2-01) — nếu khớp → 2 block: `text` (phần trước marker) + `file` (tên file từ marker, tự thêm `.md` nếu thiếu, như `extractGeneratedFile` cũ).
  3. Không khớp gì (kể cả JSON hỏng) → 1 block `text` duy nhất, nội dung = `raw` nguyên văn.
- `SerializeMessageContent`: `json.Marshal(blocks)`. Không cần xử lý đặc biệt gì thêm (test roundtrip đảm bảo serialize→parse ra lại đúng).
- Không sửa `app.go`/`extractGeneratedFile`/luồng `SendMessage` hiện tại — đó là việc của `V2-02` (ngoài phạm vi V2-01 theo spec).
- Không thêm migration DB — cột `content` vẫn là TEXT, chỉ đổi nội dung chuỗi lưu trong đó (theo plan của làn V2 trong lo-trinh-v2.md).

## Rủi ro

- Chuỗi JSON hợp lệ nhưng không phải mảng `MessageBlock` (vd `"123"`, `"[]"`) → cần coi là không khớp định dạng mới, rơi xuống bước 2/3, không trả về block rỗng vô nghĩa.
