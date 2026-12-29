# Test case — H-01: Fix tiêu đề hội thoại vỡ UTF-8

## T002 — `app_test.go`

- `TestSaveMessageTitleCatTheoRuneKhongVoUTF8`: câu hỏi tiếng Việt có dấu dài > 80 ký tự → tiêu đề đúng 80 rune đầu, `utf8.ValidString` true (không vỡ). PASS
- `TestSaveMessageTitleTrimKhoangTrangDauCuoi`: câu hỏi `"  \n hỏi gì đó \n\n  "` → tiêu đề `"hỏi gì đó"` (đã trim). PASS

## T003 — Build & test tổng hợp

```
go build ./... (app/core) — pass
go test -count=1 ./... (app/core) — 17/17 package PASS, bao gồm package gốc (sora-agent-studio/core) chứa 2 test mới
```

Ghi chú: chỉ sửa đúng đoạn sinh `title` trong `SaveMessage` (app.go), không đổi logic lưu message/luồng `SendMessage` khác.
